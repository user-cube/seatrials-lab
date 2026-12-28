package tui

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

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

// Live shows the steps of long work on the whole screen, like the other views.
// It leaves nothing in the terminal, unless the work fails: then the steps and
// the error stay there. Brief work often ends at once, so its screen only opens
// after a moment.
//
// The work runs with a context that ends when the user presses ctrl+c.
func Live(ctx context.Context, title string, brief bool, work func(context.Context, progress.Reporter) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	m := &liveModel{title: title, brief: brief, cancel: cancel, current: -1, start: time.Now(), now: time.Now(), width: 80}
	p, err := themedProgram(m, tea.WithOutput(os.Stderr), tea.WithoutSignalHandler())
	if err != nil {
		return err
	}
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
	details     bool
	history     []string
	done, total int
	best        float64 // the bar never goes back

	start, begun, now time.Time
	width, frame      int
	shown             float64 // the place of the ship, which glides
	landed            float64 // the containers that the crane took to land
	returnFrame       int     // empty-hook return; 0 when collecting cargo
	loaded            int     // the containers of the cluster, when they are known
	height            int
	stopping, ended   bool
	err               error
}

func nextFrame() tea.Cmd {
	return tea.Tick(50*time.Millisecond, func(t time.Time) tea.Msg { return frameMsg(t) })
}

func (m *liveModel) Init() tea.Cmd { return nextFrame() }

func (m *liveModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case planMsg:
		m.steps, m.took, m.current, m.best, m.shown, m.landed = msg, map[int]time.Duration{}, -1, 0, 0, 0
		m.loaded, m.returnFrame = 0, 0
		m.history, m.detail = nil, ""
	case beginMsg:
		m.finishStep()
		for i, s := range m.steps {
			if s.ID == string(msg) {
				m.current = i
			}
		}
		m.begun, m.detail, m.done, m.total = time.Now(), "", 0, 0
		if m.current >= 0 && m.current < len(m.steps) {
			m.remember(m.steps[m.current].Title)
		}
	case detailMsg:
		m.detail = progressText(string(msg))
		m.remember(m.detail)
	case countMsg:
		m.done, m.total = msg.done, msg.total
		if m.current >= 0 && m.current == m.port() {
			m.loaded = max(m.loaded, m.total)
		}
	case frameMsg:
		m.now = time.Time(msg)
		m.frame++
		if len(m.steps) > 0 {
			m.percent()
			m.move()
		}
		return m, nextFrame()
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if msg.String() == "d" {
			m.details = !m.details
		}
		if msg.String() == "ctrl+c" && !m.stopping {
			m.stopping = true
			if m.cancel != nil {
				m.cancel()
			}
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

// These are bounded progress events, not a log of commands or shell output.
func (m *liveModel) remember(text string) {
	text = ansi.Truncate(progressText(text), 500, "…")
	if text == "" || len(m.history) > 0 && strings.HasSuffix(m.history[len(m.history)-1], " · "+text) {
		return
	}
	m.history = append(m.history, short(m.now.Sub(m.start))+" · "+text)
	if len(m.history) > 8 {
		m.history = m.history[len(m.history)-8:]
	}
}

func progressText(text string) string {
	text = ansi.Strip(text)
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text)
	return strings.Join(strings.Fields(text), " ")
}

func (m *liveModel) finishStep() {
	if m.current >= 0 && m.current < len(m.steps) {
		m.took[m.current] = time.Since(m.begun)
	}
}

// startOfWait is how long a wait has to be before it gets a screen or a ship,
// which would only blink.
const startOfWait = time.Second / 2

func (m *liveModel) View() tea.View {
	if m.ended {
		if m.err == nil {
			return tea.NewView("")
		}
		return tea.NewView(m.report())
	}
	if m.brief && m.now.Sub(m.start) < startOfWait {
		return tea.NewView("")
	}
	v := tea.NewView(m.screen())
	v.AltScreen = true
	v.WindowTitle = "Sea Trials"
	return v
}

func (m *liveModel) status() string {
	if len(m.steps) == 0 {
		return "Waiting for the operation to report its steps · " + short(m.now.Sub(m.start))
	}
	return fmt.Sprintf("Elapsed %s · step %d of %d", short(m.now.Sub(m.start)), min(len(m.steps), max(0, m.current+1)), len(m.steps))
}

// screen is the view while the work runs: the steps, and the sea at the bottom.
func (m *liveModel) screen() string {
	width, height := max(1, m.width), max(1, m.height)
	header := strings.Split(branded(width, height, bold.Render(progressText(m.title)), faint.Render(m.status()))+"\n"+
		seaLine(width, height, cyan)+strings.Repeat("\n", seaGap(width, height)), "\n")
	help := cyan.Render("d") + faint.Render(" details   ") + cyan.Render("Ctrl+C") + faint.Render(" stop")
	if m.details {
		help = cyan.Render("d") + faint.Render(" hide details   ") + cyan.Render("Ctrl+C") + faint.Render(" stop")
	}
	if m.stopping {
		help = yellow.Render("Stopping safely; waiting for the current operation to exit.")
	}
	footer := []string{faint.Render(strings.Repeat("─", width)), "  " + help}

	var notes []string
	if m.detail != "" {
		notes = append(notes, "  "+cyan.Render("Now: ")+m.detail)
	}
	if m.current >= 0 && m.current < len(m.steps) && m.steps[m.current].Estimate > 0 && m.now.Sub(m.begun) > m.steps[m.current].Estimate {
		notes = append(notes, "  "+yellow.Render("Taking longer than estimated; still running."))
	}
	if m.details {
		notes = append(notes, m.recent()...)
	}
	// One step and the bar always show.
	notes = notes[:max(0, min(len(notes), height-len(header)-len(footer)-2))]
	room := height - len(header) - len(footer) - len(notes)
	trip := m.trip(room - min(len(m.steps), 6) - 1)
	body := append(m.list(max(1, room-len(trip))), notes...)
	// The sea is at the bottom, also when there are few steps.
	for len(header)+len(body)+len(trip)+len(footer) < height {
		body = append(body, "")
	}
	lines := slices.Concat(header, body, trip, footer)
	lines = lines[:min(len(lines), height)]
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, width, "…")
	}
	return strings.Join(lines, "\n")
}

// report is what stays in the terminal after work that did not end well.
func (m *liveModel) report() string {
	lines := []string{"  " + bold.Render(progressText(m.title)), "  " + faint.Render(m.status())}
	var tail []string
	if m.detail != "" {
		tail = append(tail, "  "+cyan.Render("Now: ")+m.detail)
	}
	label := "Operation failed: "
	if m.stopping {
		label = "Operation stopped: "
	}
	tail = append(tail, "  "+red.Bold(true).Render(label)+progressText(m.err.Error()))
	tail = append(tail, m.recent()...)
	if len(m.steps) > 0 {
		tail = append(tail, "  "+m.bar())
	}
	budget := len(m.steps)
	if m.height > 0 {
		budget = max(1, m.height-len(lines)-len(tail)-1) // the empty line at the end
	}
	lines = slices.Concat(lines, m.list(budget), tail)
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, max(1, m.width), "…")
	}
	// The terminal clears the last line when the program ends.
	return strings.Join(lines, "\n") + "\n"
}

// recent is the last events, as many as the height allows.
func (m *liveModel) recent() []string {
	count := min(4, len(m.history))
	if m.height > 0 {
		count = min(count, max(0, m.height-8))
	}
	lines := []string{"  " + bold.Render("Recent progress (not shell logs)")}
	for _, event := range m.history[len(m.history)-count:] {
		lines = append(lines, "  "+faint.Render(event))
	}
	return lines
}

// list draws the steps. If they do not all fit, the active one shows.
func (m *liveModel) list(budget int) []string {
	var lines []string
	start := max(0, min(m.current, len(m.steps)-1)-budget+1)
	for i := start; i < min(len(m.steps), start+budget); i++ {
		s := m.steps[i]
		name := progressText(s.Title)
		switch {
		case i < m.current:
			lines = append(lines, "  "+green.Render("✓")+" "+name+"  "+faint.Render(short(m.took[i])))
		case i == m.current && m.ended:
			mark := red.Render("✗")
			if m.stopping {
				mark = yellow.Render("!")
			}
			lines = append(lines, "  "+mark+" "+name)
		case i == m.current:
			count := ""
			if m.total > 0 {
				count = fmt.Sprintf(" · %d/%d", m.done, m.total)
			}
			lines = append(lines, "  "+cyan.Render(frames[m.frame/2%len(frames)])+" "+bold.Render(name)+"  "+faint.Render(short(m.now.Sub(m.begun))+count))
		default:
			lines = append(lines, "  "+faint.Render("· "+name))
		}
	}
	return lines
}

// port is the step where the ship is in the port: the last one that waits for
// the containers of the cluster. It is -1 if no step does.
func (m *liveModel) port() int {
	for i := len(m.steps) - 1; i >= 0; i-- {
		if m.steps[i].Containers {
			return i
		}
	}
	return -1
}

// usualContainers is a cluster of two nodes, before the tool knows more.
const usualContainers = 11

// cargo is a container for each one of the cluster. Until the cluster counts
// them, it is the number of the time before.
func (m *liveModel) cargo(rows int) cargo {
	// Reserve a fixed two-row deck for this terminal width. New cluster
	// counts change only the cargo, never the ship/quay geometry mid-trip.
	c := load(maxVisualContainers, 2, m.width, m.port() >= 0)
	c.count = min(max(1, m.containerCount()), c.columns*2)
	c.rows = 2
	return c
}

// containerCount is the real cluster count, before any visual grouping needed
// to fit the available terminal area. Eleven is only a first-run estimate.
func (m *liveModel) containerCount() int {
	port, count := m.port(), 5
	if port >= 0 {
		count = usualContainers
		if m.steps[port].Expected > 0 {
			count = m.steps[port].Expected
		}
		if m.loaded > 0 {
			count = m.loaded
		}
	}
	return count
}

// deckRows is how high the containers can be on the ship. The rest of the screen
// has the steps.
func (m *liveModel) deckRows() int {
	return 2
}

// returnFrames is the longest way back of the empty hook.
const returnFrames = 24

// move moves the ship and the crane by one frame. The ship arrives when the
// cluster starts, and its containers go to land as the ones of the cluster get
// ready. Without that step, the ship arrives at the end of the work.
func (m *liveModel) move() {
	port, part := m.port(), 1.0
	if port >= 0 {
		part = progress.Fraction(m.steps, port, 0, 0, 0)
	}
	target := 1.0
	if part > 0 {
		target = min(1, m.best/part)
	}
	load := m.cargo(m.deckRows())
	if m.shown = glide(m.shown, target, load.trip(m.width, port >= 0)); m.shown < 1 || port < 0 {
		return
	}
	ready := 0
	switch {
	case m.current > port:
		ready = load.count
	case m.current == port && m.total > 0:
		ready = load.count * m.done / m.total
	}
	if m.returnFrame > 0 {
		waiting := ready - int(m.landed)
		if m.returnFrame < returnFrames {
			// The hook hurries when cargo waits for it, so the crane keeps up
			// with a cluster that gets ready all at once.
			step := min(6, max(1, waiting))
			if m.current > port {
				step = 6
			}
			m.returnFrame = min(returnFrames, m.returnFrame+step)
			return
		}
		// Keep the hook at the ship while no more cargo is ready.
		if waiting <= 0 {
			return
		}
		m.returnFrame = 0
	}
	was, previous := m.landed, int(m.landed)
	if m.landed = unload(m.landed, ready); m.current > port {
		// The cluster is ready, so the last containers do not take their time.
		m.landed = min(float64(ready), max(m.landed, was+craneSpeed))
	}
	// Finish one delivery before starting the return, even when many ready
	// containers arrive in the same progress event.
	if int(m.landed) > previous {
		m.landed = float64(previous + 1)
		m.returnFrame = 1
	}
}

// trip is the progress of all the work, as the trip of a ship, in at most some
// lines. Without space for the port there is a flag, and then only a bar.
func (m *liveModel) trip(room int) []string {
	percent, colour := "", cyan
	if len(m.steps) > 0 {
		colour, percent = m.percent()
		percent = " " + percent
	}
	load, port := m.cargo(m.deckRows()), m.port() >= 0
	var rows []string
	switch {
	case m.now.Sub(m.start) < startOfWait:
	case port && load.trip(m.width, true) >= leastTrip && room >= craneRows+load.rows+shipRows+2:
		rows = dockReturning(load, m.shown, m.landed, m.width, m.frame, colour, float64(m.returnFrame)/returnFrames)
	case load.trip(m.width, false) >= leastTrip && room >= load.rows+shipRows+2:
		rows = sail(load, m.shown, m.width, m.frame, colour)
	}
	if rows != nil {
		if actual := m.containerCount(); port && actual > load.count {
			// The list has the exact numbers, so a small screen can go without.
			for _, note := range []string{
				fmt.Sprintf(" · %d markers represent %d containers", load.count, actual),
				fmt.Sprintf(" · %d for %d", load.count, actual),
			} {
				if ansi.StringWidth(percent+note) <= m.width {
					percent += note
					break
				}
			}
		}
		return append(append([]string{""}, rows...), percent)
	}
	if len(m.steps) == 0 {
		return nil
	}
	return []string{"  " + m.bar()}
}

func (m *liveModel) bar() string {
	colour, percent := m.percent()
	return Bar(m.best, min(32, max(10, m.width-36)), colour) + percent
}

// percent is the part of the work that is done, with its colour and a note.
func (m *liveModel) percent() (lipgloss.Style, string) {
	elapsed := time.Duration(0)
	if m.current >= 0 {
		elapsed = m.now.Sub(m.begun)
	}
	m.best = max(m.best, progress.Fraction(m.steps, m.current, elapsed, m.done, m.total))
	if !m.ended || m.err != nil {
		m.best = min(m.best, 0.99)
	}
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
	return color, color.Bold(true).Render(fmt.Sprintf(" %3d%%", int(m.best*100))) + "  " + faint.Render(note)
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
