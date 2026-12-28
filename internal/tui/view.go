package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/progress"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

type tick time.Time

// Check runs the checks of the current task and saves the results.
type Check func(ctx context.Context, r progress.Reporter) error

// The tabs of the view.
const (
	tabTask = iota
	tabChecks
	tabSolution
	tabDocs
	tabs
)

// What the user can ask for in the view, mostly of a solved task.
const (
	ViewNext  = "next"
	ViewAgain = "again"
	// ViewLeave is also for a task that is not solved.
	ViewLeave = "leave"
)

// ViewOptions is what the view needs from the commands.
type ViewOptions struct {
	Store state.Store
	Find  func(*state.Attempt) (*task.Task, error)
	// Next is the task to do after the one in the state, or nil.
	Next  func(*state.State) *task.Task
	Check Check
	// Shell is the command that opens a shell in one of the Nodes. It fails when
	// the node does not run.
	Nodes []string
	Shell func(ctx context.Context, node string) (*exec.Cmd, error)
	// Back is true when there is another screen behind the view.
	Back bool
}

type model struct {
	store            state.Store
	find             func(*state.Attempt) (*task.Task, error)
	nextTask         func(*state.State) *task.Task
	back             bool
	style            string
	appearance       appearance
	hideChecks, help bool

	now     time.Time
	task    *task.Task
	attempt *state.Attempt
	err     error

	width, height int
	body          viewport.Model

	// nodes are the ones that shell can open.
	nodes []string
	shell func(node string) (*exec.Cmd, error)
	// note says why the last key did nothing, until the next key.
	note string

	// check starts the checks. Its result comes back as a doneMsg.
	check       func()
	checking    bool
	done, total int
	checkErr    error
	frame       int
	sailed      float64 // the place of the ship during a check

	tab int
	// offsets is how far down the user was in each tab.
	offsets [tabs]int
	// asking is the question on the screen, if there is one: ViewNext,
	// ViewAgain, ViewLeave, askSolution or askNode.
	asking string
	// yes is true while the button that accepts is the chosen one.
	yes bool
	// revealed is true after the user asks for the solution of a task that is
	// not solved, so there is only one question.
	revealed bool
	// shelled is true after the user leaves a shell, for the tutorial.
	shelled bool
	// steps is how many steps of the solution show. A solved task shows all.
	steps int
	// next is the task to do after this one. It is nil when it is not solved,
	// or when it is the last one.
	next   *task.Task
	action string
	closed bool
}

const (
	askSolution = "solution"
	askNode     = "node"
)

type (
	// shellMsg has the shell to open, or why it can not open.
	shellMsg struct {
		cmd *exec.Cmd
		err error
	}
	// closedMsg comes when the user leaves the shell.
	closedMsg struct{ err error }
)

// shellNote says why a shell did not open. A shell ends with the exit code of
// its last command, so that is no error.
func shellNote(err error) string {
	var exit *exec.ExitError
	if err == nil || errors.As(err, &exit) {
		return ""
	}
	return err.Error()
}

// nodeQuestion asks for the node of the shell.
func nodeQuestion(nodes []string) string {
	out := yellow.Render("Open a shell in:") + "   "
	for i, node := range nodes {
		out += cyan.Render(fmt.Sprint(i+1)) + faint.Render(" "+node) + "   "
	}
	return out + faint.Render("Leave it with exit.")
}

// View shows the current task until the user closes it. It reads the state
// again every second, so it follows a check from another terminal. The user can
// also run the check here. The result is ViewNext with a task, ViewAgain,
// ViewLeave, or empty.
func View(ctx context.Context, o ViewOptions) (action string, next *task.Task, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	style := "light"
	if lipgloss.HasDarkBackground(os.Stdin, os.Stdout) {
		style = "dark"
	}
	var p *tea.Program
	var running sync.WaitGroup
	m := model{store: o.Store, find: o.Find, nextTask: o.Next, back: o.Back, style: style, now: time.Now(), body: viewport.New(), nodes: o.Nodes, shell: func(node string) (*exec.Cmd, error) { return o.Shell(ctx, node) }, check: func() {
		running.Go(func() { p.Send(doneMsg{o.Check(ctx, sender{p})}) })
	}}
	m.load()
	if m.solved() {
		m.tab = tabChecks // with the next task
	}
	p, err = themedProgram(m, tea.WithContext(ctx))
	if err != nil {
		return "", nil, err
	}
	end, err := p.Run()
	if wrapped, ok := end.(appearanceModel); ok {
		end = wrapped.inner
	}
	// Closing the view stops a check that is still running.
	cancel()
	running.Wait()
	if errors.Is(err, tea.ErrProgramKilled) {
		return "", nil, context.Canceled
	}
	if m, ok := end.(model); ok && err == nil {
		if m.closed {
			return "", nil, ErrClosed
		}
		return m.action, m.next, nil
	}
	return "", nil, err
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
		m.task, m.next = nil, nil
		m.restart()
		return before != nil
	}
	if before == nil || !before.StartedAt.Equal(st.Task.StartedAt) {
		m.restart()
	}
	m.next = nil
	if st.Task.FinishedAt != nil && m.nextTask != nil {
		m.next = m.nextTask(st)
	}
	if m.task == nil || m.task.ID != st.Task.ID {
		m.task, m.err = m.find(st.Task)
	}
	return before == nil || !before.StartedAt.Equal(st.Task.StartedAt) ||
		!sameTime(before.CheckedAt, st.Task.CheckedAt)
}

// restart goes back to the text of the task, for a new attempt.
func (m *model) restart() {
	m.tab, m.offsets, m.asking, m.revealed, m.shelled, m.steps = tabTask, [tabs]int{}, "", false, false, 1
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
		before := m.attempt
		if m.load() {
			m.layout()
			// Another terminal ran the check.
			if m.tab == tabTask && m.sideWidth() == 0 && before != nil && m.attempt != nil && before.StartedAt.Equal(m.attempt.StartedAt) {
				m.show(tabChecks)
			}
		}
		return m, everySecond()
	case frameMsg:
		if !m.checking {
			return m, nil
		}
		m.frame++
		m.sailed = glide(m.sailed, float64(m.done)/float64(max(1, m.total)), 20)
		if m.tab == tabChecks {
			m.layout() // the ship moves
		}
		return m, nextFrame()
	case countMsg:
		m.done, m.total = msg.done, msg.total
		return m, nil
	case doneMsg:
		m.checking, m.checkErr, m.now = false, msg.err, time.Now()
		m.load()
		if m.sideWidth() > 0 {
			m.layout()
			return m, nil
		}
		m.show(tabChecks)
		m.offsets[tabChecks] = 0
		m.body.GotoTop()
		return m, nil
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		return m, nil
	case shellMsg:
		if msg.err != nil {
			m.note = msg.err.Error()
			return m, nil
		}
		return m, tea.ExecProcess(msg.cmd, func(err error) tea.Msg { return closedMsg{err} })
	case closedMsg:
		m.note = shellNote(msg.err)
		m.shelled = m.shelled || m.note == ""
		m.now = time.Now()
		m.load()
		m.layout()
		return m, nil
	case tea.KeyPressMsg:
		m.note = ""
		if msg.String() == "ctrl+c" {
			m.closed = true
			return m, tea.Quit
		}
		if question := m.asking; question != "" {
			if question == askNode {
				m.asking = ""
				for i, node := range m.nodes {
					if msg.String() == fmt.Sprint(i+1) {
						return m, func() tea.Msg {
							cmd, err := m.shell(node)
							return shellMsg{cmd, err}
						}
					}
				}
				return m, nil
			}
			done, accepted := answer(msg.String(), &m.yes)
			if !done {
				return m, nil
			}
			if m.asking = ""; !accepted {
				return m, nil
			}
			if question == askSolution {
				m.revealed = true
				m.show(tabSolution)
				return m, nil
			}
			m.action = question
			return m, tea.Quit
		}
		if m.help {
			m.help = false
			m.layout()
			return m, nil
		}
		switch msg.String() {
		case "?":
			m.help = true
			m.layout()
			return m, nil
		case "p":
			m.hideChecks = !m.hideChecks
			m.layout()
			return m, nil
		case "1", "2", "3", "4":
			m.choose(int(msg.String()[0] - '1'))
			return m, nil
		case "tab", "right":
			m.turn(1)
			return m, nil
		case "shift+tab", "left":
			m.turn(-1)
			return m, nil
		case "s":
			m.toggle(tabSolution)
			return m, nil
		case "d":
			m.toggle(tabDocs)
			return m, nil
		case "enter", "space":
			if m.tab == tabSolution && m.stepsLeft() > 0 {
				m.nextStep()
				return m, nil
			}
		case "a":
			if m.tab == tabSolution && m.stepsLeft() > 0 {
				m.steps += m.stepsLeft()
				m.layout()
			}
			return m, nil
		case "o":
			// The checks report to the screen, which a shell takes over.
			if m.task != nil && len(m.nodes) > 0 && !m.checking {
				m.asking = askNode
			}
			return m, nil
		case "n":
			if m.next != nil && !m.checking {
				m.asking = ViewNext
			}
			return m, nil
		case "r":
			if m.solved() && !m.checking {
				m.asking = ViewAgain
			}
			return m, nil
		case "x":
			if m.task != nil && !m.checking {
				m.asking = ViewLeave
			}
			return m, nil
		case "q", "esc":
			return m, tea.Quit
		case "c":
			if m.checking || m.task == nil {
				return m, nil
			}
			m.checking, m.checkErr, m.done, m.total, m.sailed = true, nil, 0, len(m.task.Checks), 0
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

func (m model) solved() bool {
	return m.task != nil && m.attempt != nil && m.attempt.FinishedAt != nil
}

// choose opens a tab. The solution of a task that is not solved asks first.
func (m *model) choose(tab int) {
	switch {
	case m.task == nil || tab == m.tab:
	case tab == tabSolution && !m.solved() && !m.revealed:
		m.asking = askSolution
	default:
		m.show(tab)
	}
}

// stepsLeft is the number of steps of the solution that do not show yet.
func (m model) stepsLeft() int {
	if m.task == nil || m.solved() {
		return 0
	}
	return max(0, len(solutionSteps(m.task.Explanation))-m.steps)
}

// nextStep shows one more step of the solution, and scrolls to its title.
func (m *model) nextStep() {
	m.steps++
	m.layout()
	m.body.SetYOffset(strings.Count(m.solution(m.steps-1), "\n"))
}

// solution renders the first steps, without the note about the others. The
// explanation of the problem shows when every step is open.
func (m model) solution(steps int) string {
	parts := solutionSteps(m.task.Explanation)
	if m.stepsLeft() > 0 {
		parts[0] = withoutAnswer(parts[0])
	}
	parts = parts[:min(len(parts), steps)]
	return Markdown(strings.Join(parts, ""), m.style, m.bodyWidth())
}

// toggle opens a tab, or goes back to the task from it.
func (m *model) toggle(tab int) {
	if m.tab == tab {
		tab = tabTask
	}
	m.choose(tab)
}

// turn opens the tab at one side. It goes past the solution while that is not
// open, so it never asks a question.
func (m *model) turn(step int) {
	to := (m.tab + step + tabs) % tabs
	if to == tabSolution && !m.solved() && !m.revealed {
		to += step
	}
	m.choose(to)
}

func (m *model) show(tab int) {
	m.offsets[m.tab] = m.body.YOffset()
	m.tab = tab
	m.layout()
	m.body.SetYOffset(m.offsets[tab])
}

func (m *model) layout() {
	if m.width == 0 {
		return
	}
	m.body.SetWidth(m.bodyWidth())
	m.body.SetHeight(max(1, m.height-taskHeaderLines-4-seaGap(m.width, m.height)-strings.Count(m.coach(), "\n")))
	offset := m.body.YOffset()
	m.body.SetContent(m.content())
	m.body.SetYOffset(offset)
}

// sideWidth is the space for the checks next to the open tab. It is 0 when the
// terminal is not wide enough, or when the tab has the checks already.
func (m model) sideWidth() int {
	if m.task != nil && m.err == nil && m.tab != tabChecks && !m.hideChecks && !m.help && m.width >= 110 && m.height >= 18 {
		return min(60, max(36, m.width/3))
	}
	return 0
}

// bodyWidth is the space for the open tab.
func (m model) bodyWidth() int {
	if side := m.sideWidth(); side > 0 {
		return m.width - side - 3
	}
	return m.width
}

// side renders the checks next to the open tab. What does not fit is in the tab
// of the checks.
func (m model) side() string {
	height := m.body.Height()
	lines := strings.Split(strings.TrimRight(bold.Render("  Checks")+"\n\n"+m.checks(m.sideWidth()), "\n"), "\n")
	if len(lines) > height {
		lines = append(lines[:max(0, height-1)], "  "+faint.Render("Press ")+cyan.Render("2")+faint.Render(" to see all of them."))
	}
	return strings.Join(lines, "\n")
}

func (m model) content() string {
	if m.help {
		return Markdown("## Keyboard shortcuts\n\n"+
			"- `c` Check your work\n- `o` Open a node shell; use exit to return\n"+
			"- `1`–`4` Choose a tab; Tab / Shift+Tab cycle tabs\n"+
			"- `p` Show or hide the checks panel (wide terminals)\n"+
			"- `s` Solution · `d` Documentation\n"+
			"- Enter / Space: next solution step; `a`: reveal all steps\n"+
			"- `n` Next task · `r` Repeat solved task\n"+
			"- `x` Leave task and delete its machines (asks first)\n"+
			"- ↑↓ / PgUp / PgDown: scroll · Home / End: top / bottom\n"+
			"- `q` / Esc: close or go back; Ctrl+C: close all screens\n\n"+
			"Press any key to return.", m.style, m.bodyWidth())
	}
	switch {
	case m.err != nil:
		return "  " + m.err.Error()
	case m.task == nil:
		return "  No task in progress. Start one with: seatrials start <task>"
	}
	switch m.tab {
	case tabChecks:
		return m.checks(m.width)
	case tabSolution:
		steps := m.steps
		if m.solved() {
			steps = len(solutionSteps(m.task.Explanation))
		}
		out := m.solution(steps)
		if left := m.stepsLeft(); left > 0 {
			all := m.steps + left
			out += "\n  " + yellow.Render(fmt.Sprintf("Step %d of %d.", m.steps, all)) + " Try it, and press " + cyan.Render("enter") +
				" for the next step, or " + cyan.Render("a") + " for all of them.\n"
		}
		return out
	case tabDocs:
		return Docs(m.task.Exam, m.bodyWidth())
	}
	return Statement(m.task, m.style, m.bodyWidth())
}

// sailing shows a check that runs: the ship arrives with the last one.
func (m model) sailing(width int) string {
	text := bold.Render("Checking your work") + faint.Render(fmt.Sprintf(" · %d of %d", m.done, m.total))
	sea := min(width-4, 40)
	if load := load(5, 2, sea, false); load.trip(sea, false) >= leastTrip {
		text = "\n" + strings.Join(sail(load, m.sailed, sea, m.frame, cyan), "\n") + "\n\n" + text
	}
	return box(width).Render(text) + "\n\n"
}

// checks renders the results, and what comes next when the task is solved.
func (m model) checks(width int) string {
	out := ""
	if m.checking {
		out = m.sailing(width)
		if m.attempt.CheckedAt == nil {
			return out
		}
	}
	if m.checkErr != nil {
		out += box(width).Render(red.Bold(true).Render("The check did not run")+"\n"+m.checkErr.Error()+
			"\n\nThis is a validation error, not a failed task check. Press c to retry.") + "\n\n"
		if m.attempt.CheckedAt != nil {
			out += box(width).Render(yellow.Render("Previous results — not updated by this run")) + "\n\n"
		}
	}
	if m.attempt.CheckedAt == nil {
		if out != "" {
			return out
		}
		return box(width).Render("You have not checked your work yet. Press " + cyan.Render("c") + " to do it, as many times as you want.")
	}
	out += results(m.attempt, width, "Press 3 to compare your work with the solution.")
	if m.next != nil {
		out += "\n" + box(width).Render(bold.Render("Next")+"  "+m.next.Title+faint.Render(fmt.Sprintf(" · %d minutes · press ", m.next.Minutes))+cyan.Render("n")) + "\n"
	}
	return out
}

// tabBar renders the names of the tabs, with the open one marked.
func (m model) tabBar() string {
	names := [tabs]string{"1 Task", "2 Checks", "3 Solution", "4 Docs"}
	style := [tabs]lipgloss.Style{}
	if m.attempt != nil && m.attempt.CheckedAt != nil {
		passed := 0
		for _, r := range m.attempt.Results {
			if r.Passed {
				passed++
			}
		}
		names[tabChecks] += fmt.Sprintf(" %d/%d", passed, len(m.attempt.Results))
		style[tabChecks] = scoreColor(passed, len(m.attempt.Results))
	}
	out := " "
	if m.width < 55 {
		names = [tabs]string{"1 Task", "2 Checks", "3 Sol.", "4 Docs"}
	}
	if m.width < 40 {
		for i := range names {
			if i != m.tab {
				names[i] = fmt.Sprint(i + 1)
			}
		}
	}
	for i, name := range names {
		s := style[i]
		if i == m.tab {
			s = cyan.Bold(true).Reverse(true)
		}
		out += s.Render(" "+name+" ") + "  "
	}
	return out
}

// The exam and results views retain their three-line summaries.
const headerLines = 3
const taskHeaderLines = 2

func (m model) header() string {
	if m.task == nil || m.attempt == nil {
		return branded(m.width, m.height, bold.Render("Sea Trials"), "")
	}
	width := m.width - brandSpace(m.width, m.height)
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
	name := m.task.Title
	if name == "" {
		name = m.task.ID
	}
	accent := cyan
	if m.task.Exam != nil {
		accent = themedAccent(m.task.Exam.ID, m.appearance, m.style != "light")
		name = m.task.Exam.Name + " · " + name
	}
	name = accent.Bold(true).Render(ansi.Truncate(name, max(1, width-lipgloss.Width(status)-5), "…"))
	gap := max(1, width-lipgloss.Width(name)-lipgloss.Width(status)-4)
	score := faint.Render(fmt.Sprintf("%d checks, none run yet", len(m.task.Checks)))
	if m.attempt.CheckedAt != nil {
		score = scoreColor(got, total).Bold(true).Render(fmt.Sprintf("%d%%", 100*got/max(1, total))) + fmt.Sprintf(" · %d of %d points", got, total)
		if m.width >= 100 {
			score = Bar(float64(got)/float64(max(1, total)), 12, scoreColor(got, total)) + " " + score + faint.Render(" · "+ago(m.now.Sub(*m.attempt.CheckedAt)))
		}
	}
	if m.checking {
		score = yellow.Render(fmt.Sprintf("%s %d of %d checks · %d%%", frames[m.frame/2%len(frames)], m.done, m.total, 100*m.done/max(1, m.total)))
	}
	clock := duration(m.attempt.Elapsed(m.now)) + " / " + duration(time.Duration(m.task.Minutes)*time.Minute)
	clockStyle := cyan
	if m.attempt.Elapsed(m.now) > time.Duration(m.task.Minutes)*time.Minute {
		clockStyle = red
	} else if m.solved() {
		clockStyle = green
	}
	return branded(m.width, m.height, name+strings.Repeat(" ", gap)+status, clockStyle.Render(clock)+"   "+score)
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
	quit, tabLine := "close", ""
	if m.back {
		quit = "back"
	}
	help := ""
	if m.task != nil {
		tabLine = m.tabBar()
		if m.next != nil {
			help += key("n", "next task") + "   "
		}
		if m.solved() {
			help += key("r", "do it again") + "   "
		}
		if m.tab == tabSolution && m.stepsLeft() > 0 {
			help += key("enter", "next step") + "   " + key("a", "all") + "   "
		}
		if !m.solved() {
			help += key("c", "check") + "   " + key("o", "shell") + "   "
		}
		help += key("1-4", "tabs") + "   "
		if m.tab != tabSolution || m.stepsLeft() == 0 {
			help += key("x", "leave") + "   "
		}
	}
	if m.width >= 100 {
		help += key("↑↓", "scroll") + "   "
	}
	help += key("q", quit)
	if m.width < 110 && m.task != nil {
		help = key("c", "check") + "  " + key("o", "shell") + "  " + key("1-4", "tabs") + "  " + key("q", quit)
		if m.solved() {
			help = key("r", "do it again") + "  " + key("1-4", "tabs") + "  " + key("q", quit)
			if m.next != nil {
				help = key("n", "next task") + "  " + help
			}
		}
		if m.tab == tabSolution && m.stepsLeft() > 0 {
			help = key("enter", "next step") + "  " + key("a", "all") + "  " + key("q", quit)
		}
	}
	if m.width >= 110 {
		help += "   " + key("p", "panel")
	}
	help += "   " + key("?", "help")
	if m.width < 45 && m.task != nil {
		help = key("c", "check") + " " + key("o", "shell") + " " + key("?", "help") + " " + key("q", quit)
	}
	if m.help {
		help = faint.Render("Press any key to return")
	}
	if !m.body.AtBottom() {
		help += "   " + yellow.Render("↓ more below")
	}
	if m.asking == askNode {
		help = nodeQuestion(m.nodes)
	}
	if m.note != "" {
		help = yellow.Render(m.note)
	}
	body := m.body.View()
	if m.sideWidth() > 0 {
		body = beside(body, m.side(), m.body.Height())
	}
	cut := func(s string) string { return ansi.Truncate(s, max(1, m.width), "…") }
	sea := cyan
	if m.task != nil && m.task.Exam != nil {
		sea = themedAccent(m.task.Exam.ID, m.appearance, m.style != "light")
	}
	v := tea.NewView(m.header() + "\n" + seaLine(m.width, m.height, sea) + "\n" + strings.Repeat("\n", seaGap(m.width, m.height)) + cut(tabLine) + "\n" + m.coach() + body + "\n" + line + "\n" + cut("  "+help))
	v.AltScreen = true
	v.WindowTitle = "Sea Trials"
	if confirmation := m.confirmation(); confirmation != "" {
		v.Content = confirmation
	}
	return v
}
