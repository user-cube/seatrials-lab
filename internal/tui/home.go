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
	"github.com/charmbracelet/x/ansi"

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
	dark           bool
	appearance     appearance

	// newer waits for the search for a newer version, which goes to release.
	newer   func() *Release
	release *Release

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
// The menu does not wait for newer, which says if there is a newer version.
func Home(ctx context.Context, exams []*task.Exam, all []*task.Task, st *state.State, last *Choice, newer func() *Release) (*Choice, error) {
	m := newHome(exams, all, st, last)
	m.newer = newer
	m.dark = lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
	end, err := runProgram(m, tea.WithContext(ctx))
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
			rows = append(rows, homeRow{name: "Continue"}, r, homeRow{})
		}
	}
	rows = append(rows, m.examRows("Practice", "", false)...)
	rows = append(rows, m.examRows("Experimental exams", "tasks may contain mistakes", true)...)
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
			text = fmt.Sprintf("%d/%d solved", solved, all)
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
				if a.CheckedAt != nil {
					passed := 0
					for _, r := range a.Results {
						if r.Passed {
							passed++
						}
					}
					note += fmt.Sprintf(" · %d/%d checks passed", passed, len(a.Results))
				}
				title := t.Title
				if title == "" {
					title = t.ID
				}
				return homeRow{Choice{HomeContinueTask, ""}, title, note}, true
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

type releaseMsg struct{ *Release }

func (m homeModel) Init() tea.Cmd {
	if m.newer == nil {
		return everySecond()
	}
	return tea.Batch(everySecond(), func() tea.Msg { return releaseMsg{m.newer()} })
}

// updateNote says that there is a newer version, with the command if there is
// room for all of it. When the menu closes, the terminal shows it too.
func (m homeModel) updateNote(room int) string {
	if m.release == nil || m.mocks { // that list needs its title
		return ""
	}
	note := yellow.Render("Version " + m.release.Version + " is available")
	if long := note + faint.Render("  ·  "+m.release.Command); ansi.StringWidth(long) <= room {
		return long
	}
	if ansi.StringWidth(note) > room {
		return yellow.Render(m.release.Version + " is out")
	}
	return note
}

func (m homeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	last := len(m.choices()) - 1
	switch msg := msg.(type) {
	case tick:
		m.now, cmd = time.Time(msg), everySecond()
	case releaseMsg:
		m.release = msg.Release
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
	rows := m.rows()
	width := m.menuWidth()
	fit := func(s string) string { return ansi.Truncate(s, width, "…") }
	var lines []string
	line, at := 0, 0
	for _, r := range rows {
		if r.choice.Do == "" {
			text := ""
			if r.name != "" {
				text = "  " + bold.Render(r.name)
				if width >= 65 && r.note != "" {
					text += faint.Render(" · " + r.note)
				}
			}
			lines = append(lines, fit(text))
			continue
		}
		selected := at == m.selected
		if selected {
			line = len(lines)
		}
		at++
		lines = append(lines, m.renderRow(r, selected, width)...)
	}
	m.body.SetWidth(width)
	m.body.SetHeight(max(1, m.height-m.headerHeight()-3))
	m.body.SetContent(strings.Join(lines, "\n"))
	switch top, height := m.body.YOffset(), m.body.Height(); {
	case m.selected == 0:
		m.body.GotoTop() // with the title of the group
	case line < top:
		m.body.SetYOffset(line)
	case line+m.rowHeight() > top+height:
		m.body.SetYOffset(line + min(height, m.rowHeight()) - height)
	}
}

func (m homeModel) headerHeight() int {
	if m.height < 15 {
		return 1
	}
	return 3
}

func (m homeModel) rowHeight() int {
	if m.height < 20 {
		return 1
	}
	return 2
}

func (m homeModel) menuWidth() int {
	if m.width >= 116 && m.height >= 24 {
		return m.width - 43
	}
	return max(1, m.width)
}

func (m homeModel) exam(id string) *task.Exam {
	for _, e := range m.exams {
		if e.ID == id {
			return e
		}
	}
	return nil
}

func (m homeModel) renderRow(r homeRow, selected bool, width int) []string {
	accent := m.accent(r.choice.Exam)
	edge := " "
	if selected {
		edge = accent.Render("▌")
	}
	name := bold.Render(r.name)
	if r.choice.Exam != "" {
		name = accent.Bold(true).Render(r.name)
	}
	text, note := edge+" "+name, r.note
	if e := m.exam(r.choice.Exam); e != nil && (r.choice.Do == HomeTasks || r.choice.Do == HomeMock) {
		if !m.mocks {
			solved, total := solvedOf(m.tasks[e.ID], m.st.Best)
			barWidth := 12
			if width < 55 {
				barWidth = 6
			}
			text += strings.Repeat(" ", max(2, 9-lipgloss.Width(r.name))) +
				Bar(float64(solved)/float64(max(1, total)), barWidth, accent) + "  " + r.note
		}
		note = e.Title
		if e.Experimental {
			note += " · experimental"
		}
		if m.rowHeight() == 1 && m.mocks {
			text += "  " + faint.Render(note)
		} else if m.rowHeight() == 1 && e.Experimental {
			text += yellow.Render(" · experimental")
		}
	} else if m.rowHeight() == 1 {
		text += "  " + faint.Render(note)
	}
	lines := []string{text}
	if m.rowHeight() > 1 {
		lines = append(lines, "  "+faint.Render(note))
	}
	for i, s := range lines {
		s = ansi.Truncate(s, width, "…")
		if selected {
			s = paint(selectionSurface(m.appearance, m.dark).Width(width), s)
		}
		lines[i] = s
	}
	return lines
}

// The preview explains the focused choice, without performing any lab work.
func (m homeModel) preview() string {
	c := m.choices()[m.selected]
	title, text, command := "Your next session", "Choose a certification to practise on real local machines.", "seatrials"
	if e := m.exam(c.Exam); e != nil && (c.Do == HomeTasks || c.Do == HomeMock) {
		title = m.accent(e.ID).Bold(true).Render(e.Name) + "\n" + bold.Render(e.Title)
		solved, total := solvedOf(m.tasks[e.ID], m.st.Best)
		text = fmt.Sprintf("%d of %d tasks solved", solved, total)
		command = "seatrials " + e.ID
		if c.Do == HomeMock {
			text = "Several tasks. One clock.\nNo help until the end."
			command += " --exam"
		}
		if e.Experimental {
			text += "\n\n" + yellow.Render("Experimental") + "\nTasks may contain mistakes.\nCheck solutions and official docs."
		}
	} else {
		switch c.Do {
		case HomeContinueTask, HomeContinueExam:
			r, _ := m.inProgress()
			title, text, command = "Pick up where you left off", r.name+"\n\n"+r.note, "seatrials view"
			if c.Do == HomeContinueExam {
				command = "seatrials " + c.Exam + " --exam"
			}
		case HomeTutorial:
			title, text, command = "Start with the tutorial", "A guided task: open a shell,\nsolve the problem and check it.\n\nAbout 10 minutes, including setup.\nDoes not count in your results.", "seatrials tutorial"
		case homeMocks:
			title, text = "Test yourself", "Several tasks with one clock.\nChoose your certification next.\n\nReview your score, checks and\nsolutions when you finish."
		case HomeOpen:
			title, text, command = "Your own environment", "Choose nodes, Kubernetes version\nand tools. No task, no timer.\n\nYour open lab stays separate\nfrom the machines used by tasks.", "seatrials open"
		case HomeBreak:
			title, text, command = "Practise troubleshooting", "Introduce a fault in your open lab,\nthen find and repair it.", "seatrials break"
		case HomeLeave:
			title, text, command = "Leave the task lab", "Delete the task's machines.\nYour saved results will be kept.\n\nYou will be asked to confirm.", "seatrials leave"
		}
	}
	return lipgloss.NewStyle().Width(38).Render(faint.Render("SESSION PREVIEW") + "\n\n" + bold.Render(title) + "\n\n" + text + "\n\n" + faint.Render("CLI shortcut") + "\n" + cyan.Render(command))
}

func (m homeModel) View() tea.View {
	cut := func(s string) string { return ansi.Truncate(s, max(1, m.width), "…") }
	line := faint.Render(strings.Repeat("─", max(0, m.width)))
	key := func(k, text string) string { return cyan.Render(k) + faint.Render(" "+text) }
	title, enter, quit := "Hands-on certification practice", "open", "close"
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
	help := key("↑↓", "choose") + "   " + key("enter", enter) + "   " + key("q", quit) + "   " + key("t", "theme")
	if !m.body.AtBottom() {
		help += "   " + yellow.Render("↓ more below")
	}
	name := cyan.Bold(true).Render("Sea Trials")
	header, space := cut("  "+name), ""
	note := m.updateNote(m.width - 2 - brandSpace(m.width, m.height))
	if m.headerHeight() == 1 && note != "" {
		header = cut("  " + name + "  " + m.updateNote(m.width-14))
	}
	if m.headerHeight() > 1 {
		if note == "" {
			note = faint.Render(title)
		}
		header = branded(m.width, m.height, name+faint.Render("  /  LOCAL LABS"), note)
		space = "\n" // between the waves and the menu
	}
	body := m.body.View()
	if m.menuWidth() < m.width {
		body = beside(body, m.preview(), m.body.Height())
	}
	v := tea.NewView(header + "\n" + seaLine(m.width, m.height, cyan) + "\n" + space + body + "\n" + line + "\n" + cut("  "+help))
	v.AltScreen = true
	v.WindowTitle = "Sea Trials"
	return v
}
