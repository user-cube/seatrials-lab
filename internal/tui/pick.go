package tui

import (
	"context"
	"errors"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

type pickModel struct {
	tasks []*task.Task
	best  map[string]state.Best
	// current is the task in progress, if there is one.
	current  string
	selected int
	// back is true when there is another screen behind the list.
	back           bool
	chosen, closed bool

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

// newPick selects the task in progress. Without one, it selects the first task
// that is not solved, after the last one that the user started.
func newPick(tasks []*task.Task, st *state.State) pickModel {
	m := pickModel{tasks: tasks, best: st.Best, body: viewport.New()}
	last := 0
	if st.Task != nil && !st.Exam.Running() {
		for i, t := range tasks {
			if t.ID == st.Task.ID {
				last = i
				if st.Task.FinishedAt == nil {
					m.current, m.selected = t.ID, i
					return m
				}
			}
		}
	}
	m.selected = last
	for i := range tasks {
		if next := (last + i) % len(tasks); !st.Best[tasks[next].ID].Solved() {
			m.selected = next
			break
		}
	}
	return m
}

func (m pickModel) Init() tea.Cmd { return nil }

func (m pickModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			m.closed = true
			return m, tea.Quit
		case "q", "esc":
			return m, tea.Quit
		case "enter":
			m.chosen = true
			return m, tea.Quit
		case "up", "k":
			m.selected--
		case "down", "j":
			m.selected++
		case "pgup":
			m.selected -= 5
		case "pgdown":
			m.selected += 5
		case "g", "home":
			m.selected = 0
		case "G", "end":
			m.selected = len(m.tasks) - 1
		}
		m.selected = min(len(m.tasks)-1, max(0, m.selected))
	}
	m.layout()
	return m, nil
}

// layout draws the list again, and scrolls it so the selected task shows.
func (m *pickModel) layout() {
	if m.width == 0 {
		return
	}
	m.body.SetWidth(m.width)
	m.body.SetHeight(max(2, m.height-pickHeader-3))
	text, line := rows(m.tasks, m.best, m.tasks[m.selected].ID, m.current)
	m.body.SetContent(text)
	switch top, height := m.body.YOffset(), m.body.Height(); {
	case m.selected == 0:
		m.body.GotoTop() // with the name of the domain
	case line < top:
		m.body.SetYOffset(line)
	case line+2 > top+height:
		m.body.SetYOffset(line + 2 - height)
	}
}

// pickHeader is the height of the part above the first line.
const pickHeader = 2

func (m pickModel) View() tea.View {
	cut := lipgloss.NewStyle().MaxWidth(max(1, m.width))
	line := faint.Render(strings.Repeat("─", max(0, m.width)))
	key := func(k, text string) string { return cyan.Render(k) + faint.Render(" "+text) }
	start, quit := "start", "close"
	if m.back {
		quit = "back"
	}
	if m.tasks[m.selected].ID == m.current {
		start = "continue"
	}
	help := key("↑↓", "choose") + "   " + key("enter", start) + "   " + key("q", quit)
	if !m.body.AtBottom() {
		help += "   " + yellow.Render("↓ more below")
	}
	v := tea.NewView(cut.Render("  "+examTitle(m.tasks[0].Exam)) + "\n" + cut.Render(solvedBar(m.tasks, m.best)) + "\n" +
		line + "\n" + m.body.View() + "\n" + line + "\n" + cut.Render("  "+help))
	v.AltScreen = true
	v.WindowTitle = "Sea Trials"
	return v
}
