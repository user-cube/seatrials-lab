package tui

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/user-cube/seatrials-lab/internal/progress"
)

type (
	planMsg   []progress.Step
	beginMsg  string
	detailMsg string
	countMsg  struct{ done, total int }
	doneMsg   struct{ err error }
	frameMsg  time.Time
)

var frames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Live shows the steps of long work, with a bar that covers all of them. With
// brief, it leaves nothing on the screen when the work succeeds.
//
// The work runs with a context that ends when the user presses ctrl+c.
func Live(ctx context.Context, title string, brief bool, work func(context.Context, progress.Reporter) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	m := &liveModel{title: title, brief: brief, cancel: cancel, current: -1, start: time.Now(), now: time.Now(), width: 80}
	p := tea.NewProgram(m, tea.WithOutput(os.Stderr), tea.WithoutSignalHandler())
	result := make(chan error, 1)
	go func() {
		err := work(ctx, sender{p})
		result <- err
		p.Send(doneMsg{err})
	}()
	if _, err := p.Run(); err != nil {
		cancel()
		<-result
		return err
	}
	return <-result
}

// sender turns the events of the work into messages for the screen.
type sender struct{ p *tea.Program }

func (s sender) Plan(steps []progress.Step) { s.p.Send(planMsg(steps)) }
func (s sender) Begin(id string)            { s.p.Send(beginMsg(id)) }
func (s sender) Detail(text string)         { s.p.Send(detailMsg(text)) }
func (s sender) Count(done, total int)      { s.p.Send(countMsg{done, total}) }

type liveModel struct {
	title  string
	brief  bool
	cancel func()

	steps       []progress.Step
	took        map[int]time.Duration
	current     int
	detail      string
	done, total int
	best        float64 // the bar never goes back

	start, begun, now time.Time
	width, frame      int
	stopping, ended   bool
	err               error
}

func nextFrame() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg { return frameMsg(t) })
}

func (m *liveModel) Init() tea.Cmd { return nextFrame() }

func (m *liveModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case planMsg:
		m.steps, m.took, m.current, m.best = msg, map[int]time.Duration{}, -1, 0
	case beginMsg:
		m.finishStep()
		for i, s := range m.steps {
			if s.ID == string(msg) {
				m.current = i
			}
		}
		m.begun, m.detail, m.done, m.total = time.Now(), "", 0, 0
	case detailMsg:
		m.detail = string(msg)
	case countMsg:
		m.done, m.total = msg.done, msg.total
	case frameMsg:
		m.now = time.Time(msg)
		m.frame++
		return m, nextFrame()
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.stopping = true
			m.cancel()
		}
	case doneMsg:
		m.now, m.err, m.ended = time.Now(), msg.err, true
		if msg.err == nil {
			m.finishStep()
			m.current = len(m.steps)
		}
		return m, tea.Quit
	}
	return m, nil
}

func (m *liveModel) finishStep() {
	if m.current >= 0 && m.current < len(m.steps) {
		m.took[m.current] = time.Since(m.begun)
	}
}

func (m *liveModel) View() tea.View {
	if m.ended && m.brief && m.err == nil {
		return tea.NewView("")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n  %s\n\n", bold.Render(m.title))
	titles := 0
	for _, s := range m.steps {
		titles = max(titles, lipgloss.Width(s.Title))
	}
	for i, s := range m.steps {
		name := fmt.Sprintf("%-*s", titles, s.Title)
		switch {
		case i < m.current:
			fmt.Fprintf(&b, "  %s %s  %s\n", green.Render("✓"), name, faint.Render(short(m.took[i])))
		case i == m.current && m.ended:
			fmt.Fprintf(&b, "  %s %s\n", red.Render("✗"), name)
		case i == m.current:
			line := fmt.Sprintf("  %s %s  %s", cyan.Render(frames[m.frame%len(frames)]), bold.Render(name),
				faint.Render(strings.TrimSpace(short(m.now.Sub(m.begun))+"  "+m.detail)))
			b.WriteString(lipgloss.NewStyle().MaxWidth(m.width).Render(line) + "\n")
		default:
			fmt.Fprintf(&b, "  %s\n", faint.Render("· "+name))
		}
	}
	if len(m.steps) > 0 {
		b.WriteString("\n  " + m.bar() + "\n")
	}
	return tea.NewView(b.String())
}

func (m *liveModel) bar() string {
	elapsed := time.Duration(0)
	if m.current >= 0 {
		elapsed = m.now.Sub(m.begun)
	}
	m.best = max(m.best, progress.Fraction(m.steps, m.current, elapsed, m.done, m.total))
	color, note := cyan, ""
	switch {
	case m.ended && m.err == nil:
		color, note = green, "done in "+short(m.now.Sub(m.start))
	case m.ended && m.stopping:
		color, note = yellow, "stopped"
	case m.ended:
		color, note = red, "failed"
	case m.stopping:
		color, note = yellow, "stopping"
	default:
		var all time.Duration
		for _, s := range m.steps {
			all += s.Estimate
		}
		if left := time.Duration(float64(all) * (1 - m.best)); left >= 5*time.Second {
			note = "about " + short(left.Round(5*time.Second)) + " left"
		}
	}
	return Bar(m.best, min(32, max(10, m.width-36)), color) +
		color.Bold(true).Render(fmt.Sprintf(" %3d%%", int(m.best*100))) + "  " + faint.Render(note)
}

// Plain prints one line for each step, for output that is not a terminal.
type Plain struct {
	Out io.Writer

	mu    sync.Mutex
	steps []progress.Step
}

// Plan saves the steps, to number them.
func (p *Plain) Plan(steps []progress.Step) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.steps = steps
}

// Begin prints the title of the step.
func (p *Plain) Begin(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, s := range p.steps {
		if s.ID == id {
			fmt.Fprintf(p.Out, "[%d/%d] %s\n", i+1, len(p.steps), s.Title)
		}
	}
}

// Detail does nothing.
func (p *Plain) Detail(string) {}

// Count does nothing.
func (p *Plain) Count(int, int) {}
