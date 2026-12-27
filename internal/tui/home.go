package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/internal/tutorial"
)

// What the user can choose in the home screen.
const (
	HomeContinueTask = "continue-task"
	HomeContinueExam = "continue-exam"
	HomeTutorial     = "tutorial"
	HomeTasks        = "tasks"
	HomeMock         = "mock"
	HomeOpen         = "open"
	HomeBreak        = "break"
	HomeLeave        = "leave"

	// homeMocks opens the list of the exams inside the home screen.
	homeMocks = "mocks"
)

// Choice is a row of the home screen. Exam is empty when the row is not of one.
type Choice struct{ Do, Exam string }

// ErrClosed says that the user pressed ctrl+c, to leave every screen.
var ErrClosed = errors.New("closed")

type homeModel struct {
	exams []*task.Exam
	tasks map[string][]*task.Task
	st    *state.State
	now   time.Time

	// mocks shows only the exams, to choose the one of the mock exam.
	mocks          bool
	selected       int
	chosen, closed bool

	width, height int
	body          viewport.Model
}

// homeRow is one line of the list. A row without a choice is only text.
type homeRow struct {
	choice     Choice
	name, note string
}

// Home shows what the user can do, until the user chooses. The result is nil
// when the user closes it. It selects the last choice again, if there is one.
func Home(ctx context.Context, exams []*task.Exam, all []*task.Task, st *state.State, last *Choice) (*Choice, error) {
	end, err := tea.NewProgram(newHome(exams, all, st, last), tea.WithContext(ctx)).Run()
	if errors.Is(err, tea.ErrProgramKilled) {
		return nil, context.Canceled
	}
	m, ok := end.(homeModel)
	switch {
	case err != nil || !ok:
		return nil, err
	case m.closed:
		return nil, ErrClosed
	case !m.chosen:
		return nil, nil
	}
	choice := m.choices()[m.selected]
	return &choice, nil
}

func newHome(exams []*task.Exam, all []*task.Task, st *state.State, last *Choice) homeModel {
	m := homeModel{exams: exams, tasks: map[string][]*task.Task{}, st: st, now: time.Now(), body: viewport.New()}
	for _, e := range exams {
		m.tasks[e.ID], _ = task.Of(all, e.ID)
	}
	// After the tutorial come the exams.
	if last != nil && (last.Do != HomeTutorial || !st.Tutorial) {
		m.mocks = last.Do == HomeMock
		if m.selectRow(*last) {
			return m
		}
	}
	// Without work in progress, start at the exam of the last task.
	if m.choices()[0].Do == HomeTasks && st.Task != nil {
		m.selectRow(Choice{HomeTasks, st.Task.Exam})
	}
	return m
}

// selectRow selects the row with this choice, if the list has it.
func (m *homeModel) selectRow(want Choice) bool {
	for i, c := range m.choices() {
		if c == want {
			m.selected = i
			return true
		}
	}
	return false
}

// choices are the rows that the user can select, in order.
func (m homeModel) choices() []Choice {
	var out []Choice
	for _, r := range m.rows() {
		if r.choice.Do != "" {
			out = append(out, r.choice)
		}
	}
	return out
}

func (m homeModel) rows() []homeRow {
	var rows []homeRow
	learn := homeRow{Choice{HomeTutorial, ""}, "Tutorial", "learn how the tool works, with a small task"}
	if !m.mocks {
		if m.st.New() {
			rows = append(rows, homeRow{name: "Start here"}, learn, homeRow{})
		}
		if r, ok := m.inProgress(); ok {
			rows = append(rows, homeRow{name: "In progress"}, r, homeRow{})
		}
	}
	rows = append(rows, m.examRows("Exams", "", false)...)
	rows = append(rows, m.examRows("Experimental exams", "at an early stage, with possible mistakes", true)...)
	if m.mocks {
		return rows[:len(rows)-1]
	}
	open, note := "Open lab", "your own machines, without a task"
	if m.st.Open != nil && m.st.Open.Ready {
		note = openShape(m.st.Open)
	}
	rows = append(rows, homeRow{name: "More"},
		homeRow{Choice{homeMocks, ""}, "Mock exam", "several tasks with one clock, and a score at the end"},
		homeRow{Choice{HomeOpen, ""}, open, note})
	if m.st.Open != nil && m.st.Open.Ready && !m.st.Open.Empty {
		note = "break something, for you to find and repair"
		if m.st.Open.Fault != nil {
			note = "something is broken: find it and repair it"
		}
		rows = append(rows, homeRow{Choice{HomeBreak, ""}, "Surprise fault", note})
	}
	if !m.st.New() {
		rows = append(rows, learn)
	}
	if m.st.Lab != "" || m.st.Exam.Running() {
		rows = append(rows, homeRow{Choice{HomeLeave, ""}, "Leave the lab", "delete the machines of your task, and keep your results"})
	}
	return rows
}

// examRows renders a title, one row for each exam, and an empty line.
func (m homeModel) examRows(title, note string, experimental bool) []homeRow {
	rows := []homeRow{{name: title, note: note}}
	for _, e := range m.exams {
		if e.Experimental != experimental {
			continue
		}
		do, text := HomeMock, e.Title
		if !m.mocks {
			do = HomeTasks
			solved, all := solvedOf(m.tasks[e.ID], m.st.Best)
			text = Bar(float64(solved)/float64(max(1, all)), 16, green) + fmt.Sprintf("  %7s", fmt.Sprintf("%d of %d", solved, all)) +
				faint.Render("  "+e.Title)
		}
		rows = append(rows, homeRow{Choice{do, e.ID}, e.Name, text})
	}
	if len(rows) == 1 {
		return nil
	}
	return append(rows, homeRow{})
}

// inProgress is the row that continues the mock exam or the task.
func (m homeModel) inProgress() (homeRow, bool) {
	name := func(id string) string {
		for _, e := range m.exams {
			if e.ID == id {
				return e.Name
			}
		}
		return id
	}
	if e := m.st.Exam; e.Running() {
		note := fmt.Sprintf("task %d of %d · %s left", e.At+1, len(e.Tasks), duration(e.Limit()-e.Used(m.st.Task, m.now)))
		if e.Waiting {
			note += ", the clock is stopped"
		}
		return homeRow{Choice{HomeContinueExam, e.ID}, name(e.ID) + " mock exam", note}, true
	}
	a := m.st.Task
	if a == nil || a.FinishedAt != nil {
		return homeRow{}, false
	}
	if a.ID == tutorial.ID {
		return homeRow{Choice{HomeContinueTask, ""}, "Tutorial", "learn how the tool works"}, true
	}
	for _, e := range m.exams {
		for _, t := range m.tasks[e.ID] {
			if t.ID == a.ID && (a.Exam == "" || a.Exam == e.ID) {
				note := fmt.Sprintf("%s · %s of %s", e.Name, duration(a.Elapsed(m.now)), duration(time.Duration(t.Minutes)*time.Minute))
				return homeRow{Choice{HomeContinueTask, ""}, t.ID, note}, true
			}
		}
	}
	return homeRow{}, false
}

func openShape(o *state.Open) string {
	masters := fmt.Sprintf("%d masters", o.Masters)
	if o.Masters == 1 {
		masters = "1 master"
	}
	workers := fmt.Sprintf("%d workers", o.Workers)
	if o.Workers == 1 {
		workers = "1 worker"
	}
	return "start yours again: " + masters + ", " + workers
}

func (m homeModel) Init() tea.Cmd { return everySecond() }

func (m homeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	last := len(m.choices()) - 1
	switch msg := msg.(type) {
	case tick:
		m.now, cmd = time.Time(msg), everySecond()
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			m.closed = true
			return m, tea.Quit
		case "q", "esc":
			if !m.mocks {
				return m, tea.Quit
			}
			m.mocks = false
			m.selectRow(Choice{homeMocks, ""})
			last = len(m.choices()) - 1
		case "enter":
			if m.choices()[m.selected].Do != homeMocks {
				m.chosen = true
				return m, tea.Quit
			}
			m.mocks, m.selected = true, 0
			last = len(m.choices()) - 1
		case "up", "k":
			m.selected--
		case "down", "j":
			m.selected++
		case "g", "home":
			m.selected = 0
		case "G", "end":
			m.selected = last
		}
		m.selected = min(last, max(0, m.selected))
	}
	m.layout()
	return m, cmd
}

// layout draws the list again, and scrolls it so the selected row shows.
func (m *homeModel) layout() {
	if m.width == 0 {
		return
	}
	rows, names := m.rows(), 0
	for _, r := range rows {
		if r.choice.Do != "" {
			names = max(names, lipgloss.Width(r.name))
		}
	}
	cut := lipgloss.NewStyle().MaxWidth(max(1, m.width))
	var lines []string
	line, at := 0, 0
	for _, r := range rows {
		if r.choice.Do == "" {
			text := ""
			if r.name != "" {
				text = "  " + cyan.Bold(true).Render(r.name) + faint.Render("  "+r.note)
			}
			lines = append(lines, cut.Render(text))
			continue
		}
		edge, name := " ", bold
		if at == m.selected {
			edge, name, line = cyan.Render("▌"), cyan.Bold(true), len(lines)
		}
		at++
		lines = append(lines, cut.Render(edge+" "+name.Render(fmt.Sprintf("%-*s", names, r.name))+"  "+r.note))
	}
	m.body.SetWidth(m.width)
	m.body.SetHeight(max(1, m.height-homeHeader-3))
	m.body.SetContent(strings.Join(lines, "\n"))
	switch top, height := m.body.YOffset(), m.body.Height(); {
	case m.selected == 0:
		m.body.GotoTop() // with the title of the group
	case line < top:
		m.body.SetYOffset(line)
	case line+1 > top+height:
		m.body.SetYOffset(line + 1 - height)
	}
}

// homeHeader is the height of the part above the first line.
const homeHeader = 1

func (m homeModel) View() tea.View {
	cut := lipgloss.NewStyle().MaxWidth(max(1, m.width))
	line := faint.Render(strings.Repeat("─", max(0, m.width)))
	key := func(k, text string) string { return cyan.Render(k) + faint.Render(" "+text) }
	title, enter, quit := "Hands-on practice for the exams", "open", "close"
	switch m.choices()[m.selected].Do {
	case HomeContinueTask, HomeContinueExam:
		enter = "continue"
	case HomeTasks:
		enter = "choose a task"
	case HomeTutorial:
		enter = "start"
	}
	if m.mocks {
		title, enter, quit = "Choose the exam of your mock exam", "next", "back"
	}
	help := key("↑↓", "choose") + "   " + key("enter", enter) + "   " + key("q", quit)
	if !m.body.AtBottom() {
		help += "   " + yellow.Render("↓ more below")
	}
	v := tea.NewView(cut.Render("  "+bold.Reverse(true).Render(" Sea Trials ")+" "+bold.Render(title)) + "\n" +
		line + "\n" + m.body.View() + "\n" + line + "\n" + cut.Render("  "+help))
	v.AltScreen = true
	v.WindowTitle = "Sea Trials"
	return v
}
