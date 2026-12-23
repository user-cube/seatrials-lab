package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/user-cube/seatrials-lab/internal/progress"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

type tick time.Time

// Check runs the checks of the current task and saves the results.
type Check func(ctx context.Context, r progress.Reporter) error

type model struct {
	store state.Store
	find  func(*state.Attempt) (*task.Task, error)
	style string

	now     time.Time
	task    *task.Task
	attempt *state.Attempt
	err     error

	width, height int
	body          viewport.Model

	// check starts the checks. Its result comes back as a doneMsg.
	check       func()
	checking    bool
	done, total int
	checkErr    error
	frame       int

	// solution shows the solution in place of the task. An unsolved task
	// asks first.
	solution, asking bool
	// docs shows what the real exam can open in place of the task.
	docs bool
}

// View shows the current task until the user closes it. It reads the state
// again every second, so it follows a check from another terminal. The user can
// also run the check here.
func View(ctx context.Context, store state.Store, find func(*state.Attempt) (*task.Task, error), check Check) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	style := "light"
	if lipgloss.HasDarkBackground(os.Stdin, os.Stdout) {
		style = "dark"
	}
	var p *tea.Program
	var running sync.WaitGroup
	m := model{store: store, find: find, style: style, now: time.Now(), body: viewport.New(), check: func() {
		running.Go(func() { p.Send(doneMsg{check(ctx, sender{p})}) })
	}}
	m.load()
	p = tea.NewProgram(m, tea.WithContext(ctx))
	_, err := p.Run()
	// Closing the view stops a check that is still running.
	cancel()
	running.Wait()
	if errors.Is(err, tea.ErrProgramKilled) {
		return context.Canceled
	}
	return err
}

func everySecond() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tick(t) })
}

func (m model) Init() tea.Cmd { return everySecond() }

// load reads the state file and reports if the content changed.
func (m *model) load() bool {
	st, err := m.store.Load()
	if err != nil {
		changed := m.err == nil
		m.err = err
		return changed
	}
	before := m.attempt
	m.err, m.attempt = nil, st.Task
	if st.Task == nil {
		m.task, m.solution, m.asking, m.docs = nil, false, false, false
		return before != nil
	}
	if before == nil || !before.StartedAt.Equal(st.Task.StartedAt) {
		m.solution, m.asking, m.docs = false, false, false
	}
	if m.task == nil || m.task.ID != st.Task.ID {
		m.task, m.err = m.find(st.Task)
	}
	return before == nil || !before.StartedAt.Equal(st.Task.StartedAt) ||
		!sameTime(before.CheckedAt, st.Task.CheckedAt)
}

func sameTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tick:
		m.now = time.Time(msg)
		if m.load() {
			m.layout()
		}
		return m, everySecond()
	case frameMsg:
		if !m.checking {
			return m, nil
		}
		m.frame++
		return m, nextFrame()
	case countMsg:
		m.done, m.total = msg.done, msg.total
		return m, nil
	case doneMsg:
		m.checking, m.checkErr, m.now = false, msg.err, time.Now()
		m.solution, m.docs = false, false
		m.load()
		m.layout()
		m.body.GotoTop()
		return m, nil
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		return m, nil
	case tea.KeyPressMsg:
		if m.asking {
			m.asking = false
			if msg.String() == "y" {
				m.showSolution(true)
				return m, nil
			}
		}
		switch msg.String() {
		case "s":
			switch {
			case m.solution:
				m.showSolution(false)
			case !m.canShowSolution():
			case m.attempt.FinishedAt == nil:
				m.asking = true
			default:
				m.showSolution(true)
			}
			return m, nil
		case "d":
			if m.task != nil {
				m.solution, m.docs = false, !m.docs
				m.layout()
				m.body.GotoTop()
			}
			return m, nil
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "c":
			if m.checking || m.task == nil {
				return m, nil
			}
			m.checking, m.checkErr, m.done, m.total = true, nil, 0, len(m.task.Checks)
			m.check()
			return m, nextFrame()
		case "g", "home":
			m.body.GotoTop()
			return m, nil
		case "G", "end":
			m.body.GotoBottom()
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.body, cmd = m.body.Update(msg)
	return m, cmd
}

// canShowSolution is true after the first check.
func (m model) canShowSolution() bool {
	return m.task != nil && m.attempt != nil && m.attempt.CheckedAt != nil && !m.checking
}

func (m *model) showSolution(show bool) {
	m.solution, m.docs = show, false
	m.layout()
	m.body.GotoTop()
}

func (m *model) layout() {
	if m.width == 0 {
		return
	}
	m.body.SetWidth(m.width)
	m.body.SetHeight(max(1, m.height-headerLines-3))
	offset := m.body.YOffset()
	m.body.SetContent(m.content())
	m.body.SetYOffset(offset)
}

func (m model) content() string {
	switch {
	case m.err != nil:
		return "  " + m.err.Error()
	case m.task == nil:
		return "  No task in progress. Start one with: seatrials start <task>"
	}
	if m.docs {
		return Docs(m.task.Exam, m.width)
	}
	if m.solution {
		return Markdown(m.task.Explanation, m.style, m.width)
	}
	out := ""
	if m.checkErr != nil {
		out = box(m.width).Render(red.Bold(true).Render("The check did not run")+"\n"+m.checkErr.Error()) + "\n\n"
	}
	if m.attempt.CheckedAt != nil {
		out = Results(m.attempt, m.width) + "\n  " + faint.Render(strings.Repeat("─", max(0, min(m.width, maxWidth)-4))) + "\n\n"
	}
	return out + Statement(m.task, m.style, m.width)
}

// headerLines is the height of the part above the first line.
const headerLines = 3

func (m model) header() string {
	if m.task == nil || m.attempt == nil {
		return "  " + bold.Render("Sea Trials") + "\n\n"
	}
	badge := lipgloss.NewStyle().Bold(true).Reverse(true)
	status := badge.Inherit(cyan).Render(" IN PROGRESS ")
	got, total := state.Score(m.attempt.Results)
	switch {
	case m.checking:
		status = badge.Inherit(yellow).Render(" CHECKING ")
	case m.attempt.FinishedAt != nil:
		status = badge.Inherit(green).Render(" SOLVED ")
	case m.attempt.CheckedAt != nil && got < total:
		status = badge.Inherit(scoreColor(got, total)).Render(" NOT YET ")
	}
	name := bold.Render(m.task.ID)
	gap := max(1, m.width-lipgloss.Width(name)-lipgloss.Width(status)-4)

	bar := min(32, max(6, m.width-46))
	score := Bar(0, bar, cyan) + faint.Render(fmt.Sprintf("   –   %d checks, none run yet", len(m.task.Checks)))
	if m.attempt.CheckedAt != nil {
		score = ScoreBar(m.attempt.Results, bar) + faint.Render(" · "+ago(m.now.Sub(*m.attempt.CheckedAt)))
	}
	if m.checking {
		fraction := float64(m.done) / float64(max(1, m.total))
		score = Bar(fraction, bar, yellow) + yellow.Bold(true).Render(fmt.Sprintf(" %3d%%", int(fraction*100))) +
			fmt.Sprintf("  %s %d of %d checks", frames[m.frame%len(frames)], m.done, m.total)
	}
	cut := lipgloss.NewStyle().MaxWidth(max(1, m.width))
	return cut.Render("  "+name+strings.Repeat(" ", gap)+status) + "\n" +
		cut.Render("  Time   "+TimeBar(m.attempt, m.task.Minutes, bar, m.now)) + "\n" +
		cut.Render("  Score  "+score)
}

func ago(d time.Duration) string {
	switch {
	case d < 5*time.Second:
		return "now"
	case d < time.Minute:
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	}
	return fmt.Sprintf("%dm ago", int(d.Minutes()))
}

func (m model) View() tea.View {
	line := faint.Render(strings.Repeat("─", max(0, m.width)))
	key := func(k, text string) string { return cyan.Render(k) + faint.Render(" "+text) }
	help := key("c", "check") + "   "
	if m.solution {
		help += key("s", "back to the task") + "   "
	} else if m.canShowSolution() {
		help += key("s", "solution") + "   "
	}
	switch {
	case m.docs:
		help += key("d", "back to the task") + "   "
	case m.task != nil:
		help += key("d", "allowed docs") + "   "
	}
	help += key("↑↓", "scroll") + "   " + key("q", "close")
	if !m.body.AtBottom() {
		help += "   " + yellow.Render("↓ more below")
	}
	if m.asking {
		help = yellow.Render("You have not solved this task. Show the solution?") + "   " +
			key("y", "yes") + "   " + key("any other key", "no")
	}
	v := tea.NewView(m.header() + "\n" + line + "\n" + m.body.View() + "\n" + line + "\n" +
		lipgloss.NewStyle().MaxWidth(max(1, m.width)).Render("  "+help))
	v.AltScreen = true
	v.WindowTitle = "Sea Trials"
	return v
}
