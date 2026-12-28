package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

// ExamAction is what the user wants after the view of an exam task.
type ExamAction int

const (
	// ExamClose leaves the exam as it is.
	ExamClose ExamAction = iota
	// ExamGo goes to another task.
	ExamGo
	// ExamEnd ends the exam.
	ExamEnd
	// ExamTimeUp is ExamEnd because there is no time left.
	ExamTimeUp
	// ExamLeave ends the exam without a score, and deletes its VMs.
	ExamLeave
)

// The tabs of the view of an exam task.
const (
	examTask = iota
	examAll
	examDocs
	examTabs
)

// ExamOptions is what the view of an exam task needs from the commands.
type ExamOptions struct {
	Store state.Store
	Tasks []*task.Task
	// Shell is the command that opens a shell in one of the Nodes. The shell has
	// to close after the time that is left.
	Nodes []string
	Shell func(ctx context.Context, node string, left time.Duration) (*exec.Cmd, error)
}

type examModel struct {
	store      state.Store
	style      string
	appearance appearance
	task       *task.Task
	all        []*task.Task
	exam       *state.Exam
	attempt    *state.Attempt
	now        time.Time
	err        error

	tab int
	// selected is a place in the list of the tasks.
	selected int

	// nodes are the ones that shell can open, and choosing asks for one.
	nodes    []string
	shell    func(node string, left time.Duration) (*exec.Cmd, error)
	choosing bool
	// note says why the last key did nothing, until the next key.
	note string

	// asking is the action that waits for a yes.
	asking, action ExamAction
	// yes is true while the button that accepts is the chosen one.
	yes bool
	// to is the place of the task for ExamGo.
	to int

	width, height int
	body          viewport.Model
}

// ExamTask shows the current task of a mock exam, and the list of its tasks.
// The task has no text before the user starts its clock. The view closes when
// the time is up. With ExamGo, the number is the place of the task to go to.
func ExamTask(ctx context.Context, o ExamOptions, st *state.State) (ExamAction, int, error) {
	style := "light"
	if lipgloss.HasDarkBackground(os.Stdin, os.Stdout) {
		style = "dark"
	}
	m := newExam(o.Store, o.Tasks, st)
	m.style, m.nodes = style, o.Nodes
	m.shell = func(node string, left time.Duration) (*exec.Cmd, error) { return o.Shell(ctx, node, left) }
	if m.err != nil {
		return ExamClose, 0, m.err
	}
	end, err := runProgram(m, tea.WithContext(ctx))
	if errors.Is(err, tea.ErrProgramKilled) {
		return ExamClose, 0, context.Canceled
	}
	if m, ok := end.(examModel); ok && err == nil {
		return m.action, m.to, m.err
	}
	return ExamClose, 0, err
}

func newExam(store state.Store, all []*task.Task, st *state.State) examModel {
	m := examModel{store: store, all: all, exam: st.Exam, attempt: st.Task, now: time.Now(), body: viewport.New()}
	if m.task = m.find(m.exam.At); m.task == nil {
		m.err = fmt.Errorf("this version has no task %q", m.exam.Tasks[m.exam.At].ID)
	}
	return m
}

// find is the task at a place of the exam.
func (m examModel) find(place int) *task.Task {
	return task.Find(m.all, m.exam.Tasks[place].ID, m.exam.ID)
}

func (m examModel) Init() tea.Cmd { return everySecond() }

func (m examModel) left() time.Duration {
	return m.exam.Limit() - m.exam.Used(m.attempt, m.now)
}

// load reads the state. Another terminal can end the exam, with "seatrials
// start" or "reset".
func (m *examModel) load() (*state.State, error) {
	st, err := m.store.Load()
	if err == nil && (!st.Exam.Running() || st.Task == nil || st.Task.ID != m.task.ID) {
		err = errors.New("another command ended this exam")
	}
	if err == nil {
		m.exam, m.attempt = st.Exam, st.Task
	}
	return st, err
}

// change edits the state and saves it.
func (m *examModel) change(edit func(*state.State)) tea.Cmd {
	st, err := m.load()
	if err == nil {
		edit(st)
		err = m.store.Save(st)
	}
	if err != nil {
		m.err = err
		return tea.Quit
	}
	m.layout()
	return nil
}

func (m examModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tick:
		m.now = time.Time(msg)
		if _, err := m.load(); err != nil {
			m.err = err
			return m, tea.Quit
		}
		if m.left() <= 0 {
			m.action = ExamTimeUp
			return m, tea.Quit
		}
		return m, everySecond()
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
		m.now = time.Now()
		if _, err := m.load(); err != nil {
			m.err = err
			return m, tea.Quit
		}
		if m.left() <= 0 {
			m.action = ExamTimeUp
			return m, tea.Quit
		}
		m.layout()
		return m, nil
	case tea.KeyPressMsg:
		m.note = ""
		return m.key(msg)
	}
	var cmd tea.Cmd
	m.body, cmd = m.body.Update(msg)
	return m, cmd
}

func (m examModel) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.asking != ExamClose {
		asked := m.asking
		done, accepted := answer(msg.String(), &m.yes)
		if !done {
			return m, nil
		}
		m.asking = ExamClose
		if accepted {
			m.action = asked
			return m, tea.Quit
		}
		if msg.String() != "ctrl+c" {
			return m, nil
		}
	}
	if m.choosing {
		m.choosing = false
		for i, node := range m.nodes {
			if msg.String() == fmt.Sprint(i+1) {
				left := m.exam.Limit() - m.exam.Used(m.attempt, time.Now())
				return m, func() tea.Msg {
					cmd, err := m.shell(node, left)
					return shellMsg{cmd, err}
				}
			}
		}
		if msg.String() != "ctrl+c" {
			return m, nil
		}
	}
	at := m.exam.At
	switch msg.String() {
	case "1", "2", "3":
		m.show(int(msg.String()[0] - '1'))
		return m, nil
	case "tab", "right":
		m.show((m.tab + 1) % examTabs)
		return m, nil
	case "shift+tab", "left":
		m.show((m.tab + examTabs - 1) % examTabs)
		return m, nil
	case "o":
		if m.exam.Waiting {
			m.note = "A shell opens after you start the clock, with enter."
		} else {
			m.choosing = len(m.nodes) > 0
		}
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc":
		if m.tab != examTask {
			m.show(examTask)
			return m, nil
		}
		return m, tea.Quit
	case "e":
		m.asking = ExamEnd
		return m, nil
	case "x":
		m.asking = ExamLeave
		return m, nil
	case "l":
		m.toggle(examAll)
		return m, nil
	case "d":
		m.toggle(examDocs)
		return m, nil
	case "m":
		if m.exam.OneWay {
			return m, nil
		}
		place := at
		if m.tab == examAll {
			place = m.selected
		}
		return m, m.change(func(st *state.State) {
			st.Exam.Tasks[place].Flagged = !st.Exam.Tasks[place].Flagged
		})
	case "p":
		// The task before this one in the list. The first task has none.
		if m.exam.OneWay || at == 0 {
			return m, nil
		}
		m.action, m.to = ExamGo, at-1
		return m, tea.Quit
	case "n":
		if next := m.exam.Next(at); next >= 0 && !(m.exam.OneWay && m.exam.Waiting) {
			m.to = next
			if m.exam.OneWay {
				m.asking = ExamGo
				return m, nil
			}
			m.action = ExamGo
			return m, tea.Quit
		}
		if m.exam.OneWay && !m.exam.Waiting {
			m.asking = ExamEnd
		} else if !m.exam.OneWay {
			// Every task has been open, so the user chooses.
			m.show(examAll)
		}
		return m, nil
	case "enter":
		switch {
		case m.tab == examAll && (m.selected == at || m.exam.OneWay):
			m.show(examTask)
		case m.tab == examAll:
			m.action, m.to = ExamGo, m.selected
			return m, tea.Quit
		case m.tab == examDocs:
			m.show(examTask)
		case m.exam.Waiting:
			m.now = time.Now()
			return m, m.change(func(st *state.State) {
				st.Exam.Waiting, st.Task.StartedAt = false, m.now
				st.Exam.Tasks[at].Started = true
			})
		}
		return m, nil
	}
	if m.tab == examAll {
		switch msg.String() {
		case "up", "k":
			m.selected--
		case "down", "j":
			m.selected++
		case "g", "home":
			m.selected = 0
		case "G", "end":
			m.selected = len(m.exam.Tasks) - 1
		}
		m.selected = min(len(m.exam.Tasks)-1, max(0, m.selected))
		m.layout()
		return m, nil
	}
	switch msg.String() {
	case "g", "home":
		m.body.GotoTop()
		return m, nil
	case "G", "end":
		m.body.GotoBottom()
		return m, nil
	}
	var cmd tea.Cmd
	m.body, cmd = m.body.Update(msg)
	return m, cmd
}

// show opens a tab. The list starts at the current task.
func (m *examModel) show(tab int) {
	if tab == m.tab {
		return
	}
	m.tab, m.selected = tab, m.exam.At
	m.body.GotoTop()
	m.layout()
}

// toggle opens a tab, or goes back to the task from it.
func (m *examModel) toggle(tab int) {
	if m.tab == tab {
		tab = examTask
	}
	m.show(tab)
}

// sideWidth is the space for the list of the tasks next to the open tab. It is
// 0 when the terminal is not wide enough, or when the tab is the list.
func (m examModel) sideWidth() int {
	if m.tab != examAll && m.width >= 110 && m.height >= 18 {
		return min(60, max(36, m.width/3))
	}
	return 0
}

// bodyWidth is the space for the open tab.
func (m examModel) bodyWidth() int {
	if side := m.sideWidth(); side > 0 {
		return m.width - side - 3
	}
	return m.width
}

func (m *examModel) layout() {
	if m.width == 0 {
		return
	}
	m.body.SetWidth(m.bodyWidth())
	m.body.SetHeight(max(1, m.height-headerLines-4-seaGap(m.width, m.height)))
	offset := m.body.YOffset()
	if m.tab != examAll {
		m.body.SetContent(m.content())
		m.body.SetYOffset(offset)
		return
	}
	m.body.SetContent(m.list(m.width, m.selected))
	switch height := m.body.Height(); {
	case m.selected < offset:
		m.body.SetYOffset(m.selected)
	case m.selected >= offset+height:
		m.body.SetYOffset(m.selected - height + 1)
	default:
		m.body.SetYOffset(offset)
	}
}

func (m examModel) content() string {
	if m.tab == examDocs {
		return Docs(m.task.Exam, m.bodyWidth())
	}
	if m.exam.Waiting {
		title := fmt.Sprintf("Task %d is ready.", m.exam.At+1)
		text := "Press Enter to read it. The clock starts at that moment."
		if m.exam.Tasks[m.exam.At].Started {
			title = fmt.Sprintf("Task %d is ready again, with your work.", m.exam.At+1)
			text = "Press Enter to go on. The clock starts at that moment."
		}
		return box(m.bodyWidth()).Render(green.Bold(true).Render(title) + "\n\n" + text + "\n\n" +
			faint.Render("Each task has its own lab: a shell from another task no longer works. "+
				"After you start, press o for a new one, or use the command in the task in another terminal."))
	}
	// The title of a task can give the problem away, so it does not show.
	return box(m.bodyWidth()).Render(cyan.Render(m.task.Domain)+
		faint.Render(fmt.Sprintf(" · %d%% of the exam · about %d minutes", m.weight(m.exam.At), m.task.Minutes))) +
		"\n\n" + Markdown(m.task.Statement, m.style, m.bodyWidth())
}

// weight is the percentage of the score that a task is worth.
func (m examModel) weight(place int) int {
	total := 0.0
	for _, t := range m.exam.Tasks {
		total += t.Weight
	}
	return int(100*m.exam.Tasks[place].Weight/total + 0.5)
}

// list renders one line for each task. A task shows its domain and not its
// name, because the name can give the problem away. In less space, the line has
// no minutes and no domain.
func (m examModel) list(width, selected int) string {
	var b strings.Builder
	for i, t := range m.exam.Tasks {
		domain, minutes := "", 0
		if x := m.find(i); x != nil {
			domain, minutes = x.Domain, x.Minutes
		}
		mark, note := faint.Render("○"), faint.Render("not open yet")
		if t.Started {
			mark, note = cyan.Render("●"), "open for "+duration(time.Duration(t.Seconds*float64(time.Second)))
			if i == m.exam.Place(m.attempt) && !m.exam.Waiting {
				note = "open now"
			}
		}
		edge, name, flag := " ", bold, "  "
		if i == selected {
			edge, name = cyan.Render("▌"), cyan.Bold(true)
		}
		if t.Flagged {
			flag = yellow.Render("⚑ ")
		}
		line := fmt.Sprintf("%s %s %s %s%3d%%", edge, mark, name.Render(fmt.Sprintf("Task %-2d", i+1)), flag, m.weight(i))
		if width >= 65 {
			line += fmt.Sprintf(" %3d min", minutes)
			note = lipgloss.NewStyle().Width(14).Render(note) + "  " + faint.Render(domain)
		}
		row := ansi.Truncate(line+"  "+note, max(1, width), "…")
		if i == selected {
			row = paint(selectionSurface(m.appearance, m.style != "light").Width(width), row)
		}
		b.WriteString(row + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// tabBar renders the names of the tabs, with the open one marked.
func (m examModel) tabBar() string {
	out := " "
	for i, name := range [examTabs]string{"1 Task", "2 All tasks", "3 Docs"} {
		s := lipgloss.NewStyle()
		if i == m.tab {
			s = cyan.Bold(true).Reverse(true)
		}
		out += s.Render(" "+name+" ") + "  "
	}
	return out
}

func (m examModel) View() tea.View {
	cut := func(s string) string { return ansi.Truncate(s, max(1, m.width), "…") }
	line := faint.Render(strings.Repeat("─", max(0, m.width)))
	key := func(k, text string) string { return cyan.Render(k) + faint.Render(" "+text) }
	place, count, started := m.exam.At, len(m.exam.Tasks), m.exam.Started()
	name := themedAccent(m.exam.ID, m.appearance, m.style != "light").Bold(true).Render(m.task.Exam.Name) + " · " + bold.Render("Mock exam")
	status := bold.Render(fmt.Sprintf("Task %d of %d", place+1, count))
	if m.exam.Tasks[place].Flagged {
		status = yellow.Render("⚑ marked") + "   " + status
	}
	width := m.width - brandSpace(m.width, m.height)
	gap := max(1, width-lipgloss.Width(name)-lipgloss.Width(status)-4)
	clockStyle := cyan
	if m.left() <= m.exam.Limit()/10 {
		clockStyle = red
	} else if m.left() <= m.exam.Limit()/4 {
		clockStyle = yellow
	}
	clock := clockStyle.Bold(true).Render(duration(max(0, m.left()))+" left") + faint.Render(" of "+duration(m.exam.Limit()))
	if m.exam.Waiting {
		clock += faint.Render("  stopped")
	}
	progress := fmt.Sprintf("%d of %d opened", started, count)
	if width >= 65 {
		progress = Bar(float64(started)/float64(max(1, count)), 12, cyan) + "  " + progress
	}
	mode := "Review: m marks a task · no checks or solutions until the end"
	if m.exam.OneWay {
		mode = "One-way: handed-in tasks cannot be reopened"
	}
	header := branded(m.width, m.height, name+strings.Repeat(" ", gap)+status, clock+"   "+progress, faint.Render(mode))

	// A narrow terminal gets the short names, so no key is cut.
	label := func(long, short string) string {
		if m.width < 116 {
			return short
		}
		return long
	}
	var keys []string
	switch {
	case m.tab == examDocs, m.tab == examAll && m.exam.OneWay:
		keys = []string{key("1", "back to the task")}
	case m.tab == examAll:
		keys = []string{key("↑↓", "choose"), key("enter", "go to the task"), key("m", "mark"), key("1", "back")}
	default:
		if m.exam.Waiting {
			keys = append(keys, key("enter", label("start the clock", "start")))
		}
		if !m.exam.OneWay {
			if place > 0 {
				keys = append(keys, key("p", label("previous task", "prev")))
			}
			keys = append(keys, key("n", label("next task", "next")), key("m", "mark"))
		} else if !m.exam.Waiting {
			keys = append(keys, key("n", "hand in"))
		}
		if !m.exam.Waiting {
			keys = append(keys, key("o", "shell"))
		}
		keys = append(keys, key("1-3", "tabs"), key("e", label("end the exam", "end")))
		if m.width >= 116 {
			keys = append(keys, key("x", "leave"))
		}
		keys = append(keys, key("q", "close"))
	}
	help := strings.Join(keys, "   ")
	if !m.body.AtBottom() {
		help += "   " + yellow.Render("↓ more below")
	}
	question := ""
	switch m.asking {
	case ExamGo:
		question = "Hand in this task? You can not come back to it."
	case ExamLeave:
		question = "Leave the exam without a score, and delete its machines?"
	case ExamEnd:
		question = "End the exam now?"
		if closed := count - started; closed > 0 {
			question += fmt.Sprintf(" You have not opened %d of the tasks.", closed)
		}
	}
	if question != "" {
		help = key("y", "confirm") + "   " + key("enter / esc", "cancel")
	}
	if m.choosing {
		help = nodeQuestion(m.nodes)
	}
	if m.note != "" {
		help = yellow.Render(m.note)
	}
	body := m.body.View()
	if width := m.sideWidth(); width > 0 {
		// Keep the current task visible even in long exams.
		rows := strings.Split(m.list(width, m.exam.At), "\n")
		available := max(1, m.body.Height()-2)
		start := max(0, m.exam.At-available+1)
		end := min(len(rows), start+available)
		body = beside(body, bold.Render("  All tasks")+"\n\n"+strings.Join(rows[start:end], "\n"), m.body.Height())
	}
	v := tea.NewView(header + "\n" + seaLine(m.width, m.height, themedAccent(m.exam.ID, m.appearance, m.style != "light")) + "\n" + strings.Repeat("\n", seaGap(m.width, m.height)) + cut(m.tabBar()) + "\n" + body + "\n" + line + "\n" + cut("  "+help))
	v.AltScreen = true
	v.WindowTitle = "Sea Trials"
	if question != "" {
		accept, colour := "Start", cyan
		detail := "The clock keeps running until you confirm."
		if m.exam.Waiting {
			detail = "The clock is stopped while this task waits to start."
		}
		switch m.asking {
		case ExamGo:
			detail = "Delete: this task's machines. You can not come back to it.\nKeep: your separate open lab.\n" + detail
			accept, colour = "Hand in", red
		case ExamLeave:
			detail = "Delete: the exam's machines, without a score.\nKeep: your saved practice results and separate open lab.\n" + detail
			accept, colour = "Leave the exam", red
		case ExamEnd:
			detail = "Next: the exam is graded, and you see the results with the checks and solutions.\n" + detail
			accept, colour = "End the exam", yellow
		}
		v.Content = confirmationScreen(question, detail, accept, colour, m.yes, max(1, m.width), max(1, m.height))
	}
	return v
}

// ExamTime renders the time spent and the time left.
func ExamTime(e *state.Exam, a *state.Attempt, now time.Time, width int) string {
	used := e.Used(a, now)
	left := e.Limit() - used
	fraction := float64(used) / float64(max(1, e.Limit()))
	color := cyan
	switch {
	case fraction >= 0.9:
		color = red
	case fraction >= 0.75:
		color = yellow
	}
	return Bar(fraction, width, color) + color.Bold(true).Render("  "+duration(left)+" left") + faint.Render(" of "+duration(e.Limit()))
}

// domainScore is the result of one domain of a mock exam.
type domainScore struct {
	name    string
	percent int
	tasks   []*task.Task
}

// domainScores groups the tasks that the exam has, in the order of the list.
func domainScores(e *state.Exam, tasks []*task.Task) []domainScore {
	var out []domainScore
	at := map[string]int{}
	for _, t := range tasks {
		if resultOf(e, t) == nil {
			continue
		}
		if _, ok := at[t.Domain]; !ok {
			at[t.Domain] = len(out)
			out = append(out, domainScore{name: t.Domain})
		}
		d := &out[at[t.Domain]]
		d.tasks = append(d.tasks, t)
	}
	for i, d := range out {
		sum := 0.0
		for _, t := range d.tasks {
			sum += resultOf(e, t).Fraction()
		}
		out[i].percent = int(100*sum/float64(len(d.tasks)) + 1e-9)
	}
	return out
}

func (d domainScore) title() string {
	return "  " + cyan.Bold(true).Render(d.name) + " " + scoreColor(d.percent, 100).Render(fmt.Sprintf("%d%%", d.percent))
}

// resultOf is the result of a task, or nil when the exam does not have it.
func resultOf(e *state.Exam, t *task.Task) *state.ExamTask {
	for i := range e.Tasks {
		if e.Tasks[i].ID == t.ID {
			return &e.Tasks[i]
		}
	}
	return nil
}

// scoreOf renders the mark of a task, and its points and time.
func scoreOf(r *state.ExamTask, minutes int) (mark, note string) {
	if !r.Started {
		return red.Render("✗"), faint.Render("not opened")
	}
	got, total := state.Score(r.Results)
	c := scoreColor(got, total)
	mark = red.Render("✗")
	if got > 0 {
		mark = c.Render("◐")
	}
	if got == total {
		mark = green.Render("✓")
	}
	return mark, c.Render(fmt.Sprintf("%d of %d points", got, total)) +
		faint.Render(fmt.Sprintf(" · %s of %s", duration(time.Duration(r.Seconds*float64(time.Second))), duration(time.Duration(minutes)*time.Minute)))
}

// examScore renders the name of the exam with the verdict, the score and the time.
func examScore(e *state.Exam, tasks []*task.Task, width int) (title, score, clock string) {
	color, verdict := red, " NOT PASSED "
	if e.Passed() {
		color, verdict = green, " PASSED "
	}
	name := e.ID
	if len(tasks) > 0 {
		name = tasks[0].Exam.Name
	}
	bar := min(32, max(10, width-46))
	used := e.Used(nil, time.Time{})
	return "  " + bold.Render(name+" mock exam") + "  " + color.Bold(true).Reverse(true).Render(verdict),
		fmt.Sprintf("  Score  %s%s  %s", Bar(float64(e.Score())/100, bar, color), color.Bold(true).Render(fmt.Sprintf(" %3d%%", e.Score())),
			faint.Render(fmt.Sprintf("%d%% to pass", e.Pass))),
		fmt.Sprintf("  Time   %s  %s of %s", Bar(float64(used)/float64(max(1, e.Limit())), bar, cyan), duration(used), duration(e.Limit()))
}

// ExamReport renders the score of a mock exam that ended: the total, each
// domain, and each task with the checks that failed. The tasks are all of the
// exam, in the order of the list.
func ExamReport(e *state.Exam, tasks []*task.Task, width int) string {
	var b strings.Builder
	lost := false
	for _, d := range domainScores(e, tasks) {
		fmt.Fprintf(&b, "\n%s\n", d.title())
		for _, t := range d.tasks {
			r := resultOf(e, t)
			mark, note := scoreOf(r, t.Minutes)
			fmt.Fprintf(&b, "  %s %s  %s\n    %s\n", mark, bold.Render(t.ID), note, t.Title)
			got, total := state.Score(r.Results)
			lost = lost || !r.Started || got < total
			for _, c := range r.Results {
				if !c.Passed {
					b.WriteString(lipgloss.NewStyle().PaddingLeft(4).Width(min(width, maxWidth)).Render(
						red.Render("✗ ")+c.Name+"\n"+
							"  "+faint.Render("expected ")+c.Expected+"\n"+
							"  "+faint.Render("found    ")+c.Found) + "\n")
				}
			}
		}
	}
	if lost {
		fmt.Fprintf(&b, "\n  %s\n  %s\n", faint.Render("Read how to solve a task, or do it again:"), "seatrials solution <task>\n  seatrials start <task>")
	}
	// The score comes last, because the list can be longer than the terminal.
	title, score, clock := examScore(e, tasks, width)
	fmt.Fprintf(&b, "\n%s\n\n%s\n%s\n", title, score, clock)
	return b.String()
}

// keptGB is the most disk space that the two VMs of a task use. They share the
// part that did not change with the saved cluster, where the disk can do it.
const keptGB = 9

// ExamIntro says how the mock exam works. The last one can be nil.
func ExamIntro(x *task.Exam, e, last *state.Exam) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n  %s\n\n", examTitle(x))
	if x.Experimental {
		fmt.Fprintf(&b, "  %s\n\n", yellow.Render(experimental))
	}
	fmt.Fprintf(&b, "  %s\n", bold.Render(fmt.Sprintf("Mock exam: %d tasks, %d minutes, %d%% to pass", len(e.Tasks), e.Minutes, e.Pass)))
	lines := []string{
		"The tasks follow the weights of the domains.",
		"There are no checks and no solutions before the end.",
	}
	if e.OneWay {
		lines = append(lines, "You can not go back to a task, because its VMs are not kept.")
	} else {
		lines = append(lines, "You can leave a task and come back to it. The tool keeps its VMs until the end,",
			fmt.Sprintf("  up to %d GB for this exam. With --one-way, it keeps none and you can not go back.", keptGB*(len(e.Tasks)-1)))
	}
	lines = append(lines, "The clock stops while the tool changes to another task, 1 to 3 minutes.")
	for _, text := range lines {
		if strings.HasPrefix(text, "  ") {
			b.WriteString("  " + text + "\n")
			continue
		}
		b.WriteString("  " + faint.Render("·") + " " + text + "\n")
	}
	if len(x.Docs) > 0 {
		fmt.Fprintf(&b, "\n  %s\n", bold.Render("What you can open, as in the real exam"))
		for _, d := range x.Docs {
			fmt.Fprintf(&b, "  %s %-16s %s\n", faint.Render("·"), d.Name, cyan.Render(d.URL))
		}
	}
	if x.Offline {
		fmt.Fprintf(&b, "\n  %s\n", bold.Render("What you can open, as in the real exam"))
		fmt.Fprintf(&b, "  %s Only the manual pages, with man, and the documents in /usr/share\n", faint.Render("·"))
	}
	if last != nil && last.ID == e.ID && !last.Running() {
		fmt.Fprintf(&b, "\n  %s\n", faint.Render(fmt.Sprintf("Your last one: %d%%, with %d tasks", last.Score(), len(last.Tasks))))
	}
	return b.String() + "\n"
}
