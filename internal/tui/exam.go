package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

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
)

type examModel struct {
	store   state.Store
	style   string
	task    *task.Task
	all     []*task.Task
	exam    *state.Exam
	attempt *state.Attempt
	now     time.Time
	err     error

	// listing shows the tasks of the exam in place of the text.
	listing  bool
	selected int
	// docs shows what the real exam can open in place of the text.
	docs bool

	// asking is the action that waits for a yes.
	asking, action ExamAction
	// to is the place of the task for ExamGo.
	to int

	width, height int
	body          viewport.Model
}

// ExamTask shows the current task of a mock exam, and the list of its tasks.
// The task has no text before the user starts its clock. The view closes when
// the time is up. With ExamGo, the number is the place of the task to go to.
func ExamTask(ctx context.Context, store state.Store, all []*task.Task, st *state.State) (ExamAction, int, error) {
	style := "light"
	if lipgloss.HasDarkBackground(os.Stdin, os.Stdout) {
		style = "dark"
	}
	m := newExam(store, all, st)
	m.style = style
	if m.err != nil {
		return ExamClose, 0, m.err
	}
	end, err := tea.NewProgram(m, tea.WithContext(ctx)).Run()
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
	case tea.KeyPressMsg:
		return m.key(msg)
	}
	var cmd tea.Cmd
	m.body, cmd = m.body.Update(msg)
	return m, cmd
}

func (m examModel) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.asking != ExamClose {
		asked := m.asking
		m.asking = ExamClose
		if msg.String() == "y" {
			m.action = asked
			return m, tea.Quit
		}
		if msg.String() != "ctrl+c" {
			return m, nil
		}
	}
	at := m.exam.At
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc":
		if m.listing || m.docs {
			m.show(false)
			return m, nil
		}
		return m, tea.Quit
	case "e":
		m.asking = ExamEnd
		return m, nil
	case "l":
		m.show(!m.listing)
		return m, nil
	case "d":
		open := !m.docs
		m.show(false)
		m.docs = open
		m.layout()
		return m, nil
	case "m":
		if m.exam.OneWay {
			return m, nil
		}
		place := at
		if m.listing {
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
			m.show(true)
		}
		return m, nil
	case "enter":
		switch {
		case m.listing && (m.selected == at || m.exam.OneWay):
			m.show(false)
		case m.listing:
			m.action, m.to = ExamGo, m.selected
			return m, tea.Quit
		case m.docs:
			m.show(false)
		case m.exam.Waiting:
			m.now = time.Now()
			return m, m.change(func(st *state.State) {
				st.Exam.Waiting, st.Task.StartedAt = false, m.now
				st.Exam.Tasks[at].Started = true
			})
		}
		return m, nil
	}
	if m.listing {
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

// show opens or closes the list of tasks.
func (m *examModel) show(list bool) {
	m.listing, m.docs, m.selected = list, false, m.exam.At
	m.layout()
	if !list {
		m.body.GotoTop()
	}
}

func (m *examModel) layout() {
	if m.width == 0 {
		return
	}
	m.body.SetWidth(m.width)
	m.body.SetHeight(max(1, m.height-headerLines-3))
	offset := m.body.YOffset()
	if !m.listing {
		m.body.SetContent(m.content())
		m.body.SetYOffset(offset)
		return
	}
	m.body.SetContent(m.list())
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
	if m.docs {
		return Docs(m.task.Exam, m.width)
	}
	if m.exam.Waiting {
		title := fmt.Sprintf("Task %d is ready.", m.exam.At+1)
		text := "Press Enter to read it. The clock starts at that moment."
		if m.exam.Tasks[m.exam.At].Started {
			title = fmt.Sprintf("Task %d is ready again, with your work.", m.exam.At+1)
			text = "Press Enter to go on. The clock starts at that moment."
		}
		return box(m.width).Render(green.Bold(true).Render(title) + "\n\n" + text + "\n\n" +
			faint.Render("Each task has its own lab: a shell from another task no longer works. "+
				"Open a new one in another terminal, with the command in the task."))
	}
	// The title of a task can give the problem away, so it does not show.
	return box(m.width).Render(cyan.Render(m.task.Domain)+
		faint.Render(fmt.Sprintf(" · %d%% of the exam · about %d minutes", m.weight(m.exam.At), m.task.Minutes))) +
		"\n\n" + Markdown(m.task.Statement, m.style, m.width)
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
// name, because the name can give the problem away.
func (m examModel) list() string {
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
		if i == m.selected {
			edge, name = cyan.Render("▌"), cyan.Bold(true)
		}
		if t.Flagged {
			flag = yellow.Render("⚑ ")
		}
		line := fmt.Sprintf("%s %s %s %s%s  %s", edge, mark, name.Render(fmt.Sprintf("Task %-2d", i+1)), flag,
			fmt.Sprintf("%3d%% %3d min", m.weight(i), minutes)+"  "+fmt.Sprintf("%-14s", note), faint.Render(domain))
		b.WriteString(lipgloss.NewStyle().MaxWidth(max(1, m.width)).Render(line) + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m examModel) View() tea.View {
	cut := lipgloss.NewStyle().MaxWidth(max(1, m.width))
	line := faint.Render(strings.Repeat("─", max(0, m.width)))
	key := func(k, text string) string { return cyan.Render(k) + faint.Render(" "+text) }
	place, count, started := m.exam.At, len(m.exam.Tasks), m.exam.Started()
	name := bold.Reverse(true).Render(" "+m.task.Exam.Name+" ") + " " + bold.Render("Mock exam")
	status := bold.Render(fmt.Sprintf("Task %d of %d", place+1, count))
	if m.exam.Tasks[place].Flagged {
		status = yellow.Render("⚑ marked") + "   " + status
	}
	gap := max(1, m.width-lipgloss.Width(name)-lipgloss.Width(status)-4)
	bar := min(32, max(6, m.width-46))
	clock := ExamTime(m.exam, m.attempt, m.now, bar)
	if m.exam.Waiting {
		clock += faint.Render("  stopped")
	}
	header := cut.Render("  "+name+strings.Repeat(" ", gap)+status) + "\n" +
		cut.Render("  Time   "+clock) + "\n" +
		cut.Render("  Tasks  "+Bar(float64(started)/float64(count), bar, cyan)+fmt.Sprintf("  %d of %d opened", started, count))

	// A narrow terminal gets the short names, so no key is cut.
	label := func(long, short string) string {
		if m.width < 116 {
			return short
		}
		return long
	}
	var keys []string
	switch {
	case m.docs:
		keys = []string{key("d", "back to the task")}
	case m.listing && m.exam.OneWay:
		keys = []string{key("l", "back to the task")}
	case m.listing:
		keys = []string{key("↑↓", "choose"), key("enter", "go to the task"), key("m", "mark"), key("l", "back")}
	default:
		if m.exam.Waiting {
			keys = append(keys, key("enter", label("start the clock", "start")))
		}
		if !m.exam.OneWay {
			if place > 0 {
				keys = append(keys, key("p", label("previous task", "prev")))
			}
			keys = append(keys, key("n", label("next task", "next")), key("l", label("all tasks", "tasks")), key("m", "mark"))
		} else if !m.exam.Waiting {
			keys = append(keys, key("n", "hand in"), key("l", label("all tasks", "tasks")))
		}
		keys = append(keys, key("d", "docs"), key("e", label("end the exam", "end")), key("q", "close"))
	}
	help := strings.Join(keys, "   ")
	if !m.body.AtBottom() {
		help += "   " + yellow.Render("↓ more below")
	}
	question := ""
	switch m.asking {
	case ExamGo:
		question = "Hand in this task? You can not come back to it."
	case ExamEnd:
		question = "End the exam now?"
		if closed := count - started; closed > 0 {
			question += fmt.Sprintf(" You have not opened %d of the tasks.", closed)
		}
	}
	if question != "" {
		// The keys come first: the question can be wider than the terminal.
		help = key("y", "yes") + "   " + key("any other key", "no") + "   " + yellow.Render(question)
	}
	v := tea.NewView(header + "\n" + line + "\n" + m.body.View() + "\n" + line + "\n" + cut.Render("  "+help))
	v.AltScreen = true
	v.WindowTitle = "Sea Trials"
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

// ExamReport renders the score of a mock exam that ended: the total, each
// domain, and each task with the checks that failed. The tasks are all of the
// exam, in the order of the list.
func ExamReport(e *state.Exam, tasks []*task.Task, width int) string {
	var b strings.Builder
	color, verdict := red, " NOT PASSED "
	if e.Passed() {
		color, verdict = green, " PASSED "
	}
	name := e.ID
	if len(tasks) > 0 {
		name = tasks[0].Exam.Name
	}
	place := map[string]int{}
	for i, t := range e.Tasks {
		place[t.ID] = i
	}
	groups, order := map[string][]*task.Task{}, []string{}
	for _, t := range tasks {
		if _, ok := place[t.ID]; ok {
			if groups[t.Domain] == nil {
				order = append(order, t.Domain)
			}
			groups[t.Domain] = append(groups[t.Domain], t)
		}
	}
	lost := false
	for _, domain := range order {
		sum := 0.0
		for _, t := range groups[domain] {
			sum += e.Tasks[place[t.ID]].Fraction()
		}
		percent := int(100*sum/float64(len(groups[domain])) + 1e-9)
		fmt.Fprintf(&b, "\n  %s %s\n", cyan.Bold(true).Render(domain), scoreColor(percent, 100).Render(fmt.Sprintf("%d%%", percent)))
		for _, t := range groups[domain] {
			r := e.Tasks[place[t.ID]]
			got, total := state.Score(r.Results)
			mark, note := red.Render("✗"), faint.Render("not opened")
			if r.Started {
				c := scoreColor(got, total)
				if got > 0 {
					mark = c.Render("◐")
				}
				if got == total {
					mark = green.Render("✓")
				}
				note = c.Render(fmt.Sprintf("%d of %d points", got, total)) +
					faint.Render(fmt.Sprintf(" · %s of %s", duration(time.Duration(r.Seconds*float64(time.Second))), duration(time.Duration(t.Minutes)*time.Minute)))
			}
			fmt.Fprintf(&b, "  %s %s  %s\n    %s\n", mark, bold.Render(t.ID), note, t.Title)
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
	bar := min(32, max(10, width-46))
	fmt.Fprintf(&b, "\n  %s  %s\n\n", bold.Render(name+" mock exam"), color.Bold(true).Reverse(true).Render(verdict))
	fmt.Fprintf(&b, "  Score  %s%s  %s\n", Bar(float64(e.Score())/100, bar, color), color.Bold(true).Render(fmt.Sprintf(" %3d%%", e.Score())),
		faint.Render(fmt.Sprintf("%d%% to pass", e.Pass)))
	used := e.Used(nil, time.Time{})
	fmt.Fprintf(&b, "  Time   %s  %s of %s\n", Bar(float64(used)/float64(max(1, e.Limit())), bar, cyan), duration(used), duration(e.Limit()))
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
