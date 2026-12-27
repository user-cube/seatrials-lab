package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

type pickModel struct {
	// all are the tasks of the exam, and tasks are the ones that the filter
	// shows. Selected is a place in tasks, which can be empty.
	all, tasks []*task.Task
	best       map[string]state.Best
	// current is the task in progress, if there is one.
	current  string
	selected int
	// back is true when there is another screen behind the list.
	back           bool
	chosen, closed bool

	// filter is the text to find. While the user types it, the letters are not keys.
	filter string
	typing bool

	width, height int
	body          viewport.Model
}

// Pick shows the tasks of one exam until the user chooses one. The result is
// nil when the user closes the list, and ErrClosed says that it was with ctrl+c.
func Pick(ctx context.Context, tasks []*task.Task, st *state.State, back bool) (*task.Task, error) {
	start := newPick(tasks, st)
	start.back = back
	end, err := tea.NewProgram(start, tea.WithContext(ctx)).Run()
	if errors.Is(err, tea.ErrProgramKilled) {
		return nil, context.Canceled
	}
	if m, ok := end.(pickModel); ok && err == nil {
		if m.closed {
			return nil, ErrClosed
		}
		if m.chosen {
			return m.tasks[m.selected], nil
		}
	}
	return nil, err
}

// newPick selects the task in progress. Without one, it selects the next task.
func newPick(tasks []*task.Task, st *state.State) pickModel {
	m := pickModel{all: tasks, tasks: tasks, best: st.Best, body: viewport.New()}
	last := lastTask(tasks, st)
	if last >= 0 && st.Task.FinishedAt == nil {
		m.current, m.selected = tasks[last].ID, last
		return m
	}
	m.selected = nextPlace(tasks, st, max(0, last))
	return m
}

// lastTask is the place of the task in the state, or -1.
func lastTask(tasks []*task.Task, st *state.State) int {
	if st.Task == nil || st.Exam.Running() {
		return -1
	}
	return slices.IndexFunc(tasks, func(t *task.Task) bool { return t.ID == st.Task.ID })
}

// nextPlace is the first task that is not solved, from this place on and around
// the end. When all of them are, it is this place.
func nextPlace(tasks []*task.Task, st *state.State, from int) int {
	for i := range tasks {
		if next := (from + i) % len(tasks); !st.Best[tasks[next].ID].Solved() {
			return next
		}
	}
	return from
}

// Next is the task to do after the one that the user solved, or nil when
// there are no more.
func Next(tasks []*task.Task, st *state.State) *task.Task {
	last := lastTask(tasks, st)
	if last < 0 {
		return nil
	}
	if next := nextPlace(tasks, st, last); next != last {
		return tasks[next]
	}
	return nil
}

func (m pickModel) Init() tea.Cmd { return nil }

func (m pickModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.closed = true
			return m, tea.Quit
		}
		if m.typing && m.write(msg) {
			break
		}
		switch msg.String() {
		case "/":
			m.typing = true
		case "q":
			return m, tea.Quit
		case "esc":
			if m.filter == "" {
				return m, tea.Quit
			}
			m.find("")
		case "enter":
			if len(m.tasks) > 0 {
				m.chosen = true
				return m, tea.Quit
			}
		case "up", "k":
			m.selected--
		case "down", "j":
			m.selected++
		case "pgup":
			m.selected -= 10
		case "pgdown":
			m.selected += 10
		case "tab":
			m.jump(1)
		case "shift+tab":
			m.jump(-1)
		case "g", "home":
			m.selected = 0
		case "G", "end":
			m.selected = len(m.tasks) - 1
		}
		m.selected = max(0, min(len(m.tasks)-1, m.selected))
	}
	m.layout()
	return m, nil
}

// write changes the filter with a key. It returns false for the keys that move
// in the list, which work while the user types.
func (m *pickModel) write(msg tea.KeyPressMsg) bool {
	switch msg.String() {
	case "enter":
		m.typing = false
	case "esc":
		m.typing = false
		m.find("")
	case "backspace":
		if text := []rune(m.filter); len(text) > 0 {
			m.find(string(text[:len(text)-1]))
		}
	default:
		if msg.Text == "" {
			return false
		}
		m.find(m.filter + msg.Text)
	}
	return true
}

// find shows only the tasks that have every word of the filter in their name,
// title or domain. The selected task stays selected if it still shows.
func (m *pickModel) find(filter string) {
	var selected *task.Task
	if len(m.tasks) > 0 {
		selected = m.tasks[m.selected]
	}
	m.filter, m.tasks, m.selected = filter, nil, 0
	words := strings.Fields(strings.ToLower(filter))
	for _, t := range m.all {
		text := strings.ToLower(t.ID + " " + t.Title + " " + t.Domain)
		if slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(text, w) }) {
			continue
		}
		if t == selected {
			m.selected = len(m.tasks)
		}
		m.tasks = append(m.tasks, t)
	}
}

// jump selects the first task of the next domain, or of the one before.
func (m *pickModel) jump(step int) {
	var starts []int
	at := 0
	for i, t := range m.tasks {
		if i == 0 || t.Domain != m.tasks[i-1].Domain {
			starts = append(starts, i)
		}
		if i == m.selected {
			at = len(starts) - 1
		}
	}
	if len(starts) > 0 {
		m.selected = starts[(at+step+len(starts))%len(starts)]
	}
}

// layout draws the list again, and scrolls it so the selected task shows.
func (m *pickModel) layout() {
	if m.width == 0 {
		return
	}
	width, full := m.listWidth()
	m.body.SetWidth(width)
	m.body.SetHeight(max(2, m.height-pickHeader-3))
	if len(m.tasks) == 0 {
		m.body.SetContent("  No task has this text.")
		m.body.GotoTop()
		return
	}
	text, line := rows(m.tasks, m.best, m.tasks[m.selected].ID, m.current, full)
	m.body.SetContent(strings.TrimRight(text, "\n"))
	switch top, height := m.body.YOffset(), m.body.Height(); {
	case line-1 < top:
		m.body.SetYOffset(max(0, line-1)) // the line above can be the name of the domain
	case line+1 > top+height:
		m.body.SetYOffset(line + 1 - height)
	}
}

// listWidth is the space for the list. It is all of it when the terminal has no
// room for the details. The list is full when the titles and results fit in it.
func (m pickModel) listWidth() (width int, full bool) {
	const gap, least = 3, 36
	text, _ := rows(m.all, m.best, "", m.current, true)
	if width = lipgloss.Width(text); width+gap+least <= m.width {
		return width, true
	}
	width = 26 // the text of an empty list
	for _, t := range m.all {
		width = max(width, len(t.ID)+13, lipgloss.Width(t.Domain)+7)
	}
	if width+gap+least <= m.width {
		return width, false
	}
	return m.width, true
}

// pickHeader is the height of the part above the first line.
const pickHeader = 2

func (m pickModel) View() tea.View {
	cut := lipgloss.NewStyle().MaxWidth(max(1, m.width))
	line := faint.Render(strings.Repeat("─", max(0, m.width)))
	key := func(k, text string) string { return cyan.Render(k) + faint.Render(" "+text) }
	start, quit := "start", "close"
	var selected *task.Task
	if len(m.tasks) > 0 {
		selected = m.tasks[m.selected]
	}
	if m.back {
		quit = "back"
	}
	if selected != nil && selected.ID == m.current {
		start = "continue"
	}
	help := key("↑↓", "choose") + "   " + key("tab", "domain") + "   " + key("/", "filter") + "   " +
		key("enter", start) + "   " + key("q", quit)
	switch {
	case m.typing:
		help = key("↑↓", "choose") + "   " + key("enter", "keep the filter") + "   " + key("esc", "clear it")
	case m.filter != "":
		help = key("↑↓", "choose") + "   " + key("/", "change the filter") + "   " + key("esc", "clear it") + "   " + key("enter", start)
	}
	if !m.body.AtBottom() {
		help += "   " + yellow.Render("↓ more below")
	}
	status := solvedBar(m.all, m.best)
	if m.typing || m.filter != "" {
		cursor := ""
		if m.typing {
			cursor = cyan.Render("▏")
		}
		status = "  " + cyan.Bold(true).Render("/ ") + m.filter + cursor + faint.Render(fmt.Sprintf("   %d of %d tasks", len(m.tasks), len(m.all)))
	}
	list := m.body.View()
	listWidth, _ := m.listWidth()
	if width := m.width - listWidth - 3; width > 0 {
		side := ""
		if selected != nil {
			side = details(selected, m.best, m.current, min(width, 60))
		}
		height := m.body.Height()
		bar := faint.Render(strings.TrimSuffix(strings.Repeat(" │\n", height), "\n"))
		list = lipgloss.JoinHorizontal(lipgloss.Top, list, bar, lipgloss.NewStyle().PaddingLeft(1).MaxHeight(height).Render(side))
	}
	v := tea.NewView(cut.Render("  "+examTitle(m.all[0].Exam)) + "\n" + cut.Render(status) + "\n" +
		line + "\n" + list + "\n" + line + "\n" + cut.Render("  "+help))
	v.AltScreen = true
	v.WindowTitle = "Sea Trials"
	return v
}
