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
)

// The tabs of a task in the results of an exam.
const (
	resultChecks = iota
	resultTask
	resultSolution
	resultTabs
)

// resultsModel shows the results of a mock exam: a list of its tasks, and one
// of them when it is open.
type resultsModel struct {
	exam    *state.Exam
	all     []*task.Task
	domains []domainScore
	// tasks are the ones of the domains, in the same order.
	tasks      []*task.Task
	selected   int
	open       bool
	tab        int
	style      string
	appearance appearance

	width, height int
	body          viewport.Model
}

// ExamResults shows the results of a mock exam until the user closes them. The
// tasks are all of the exam, in the order of the list.
func ExamResults(ctx context.Context, e *state.Exam, tasks []*task.Task) error {
	m := newResults(e, tasks)
	if lipgloss.HasDarkBackground(os.Stdin, os.Stdout) {
		m.style = "dark"
	}
	_, err := runProgram(m, tea.WithContext(ctx))
	if errors.Is(err, tea.ErrProgramKilled) {
		return context.Canceled
	}
	return err
}

func newResults(e *state.Exam, tasks []*task.Task) resultsModel {
	m := resultsModel{exam: e, all: tasks, domains: domainScores(e, tasks), style: "light", body: viewport.New()}
	for _, d := range m.domains {
		m.tasks = append(m.tasks, d.tasks...)
	}
	return m
}

func (m resultsModel) Init() tea.Cmd { return nil }

func (m resultsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q", "esc":
			if !m.open {
				return m, tea.Quit
			}
			m.open = false
			m.layout()
			return m, nil
		}
		if len(m.tasks) == 0 {
			return m, nil
		}
		if !m.open {
			m.choose(msg.String())
			return m, nil
		}
		switch msg.String() {
		case "1", "2", "3":
			m.show(int(msg.String()[0] - '1'))
			return m, nil
		case "tab", "right":
			m.show((m.tab + 1) % resultTabs)
			return m, nil
		case "shift+tab", "left":
			m.show((m.tab + resultTabs - 1) % resultTabs)
			return m, nil
		case "n", "p":
			// The next task or the one before, without the list.
			step := 1
			if msg.String() == "p" {
				step = -1
			}
			if to := m.selected + step; to >= 0 && to < len(m.tasks) {
				m.selected = to
				m.show(resultChecks)
			}
			return m, nil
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

// choose moves in the list, or opens the selected task.
func (m *resultsModel) choose(key string) {
	switch key {
	case "up", "k":
		m.selected--
	case "down", "j":
		m.selected++
	case "g", "home":
		m.selected = 0
	case "G", "end":
		m.selected = len(m.tasks) - 1
	case "enter":
		m.open = true
		m.show(resultChecks)
		return
	}
	m.selected = max(0, min(len(m.tasks)-1, m.selected))
	m.layout()
}

func (m *resultsModel) show(tab int) {
	m.tab = tab
	m.body.GotoTop()
	m.layout()
}

func (m *resultsModel) layout() {
	if m.width == 0 {
		return
	}
	offset := m.body.YOffset()
	if m.open {
		m.body.SetWidth(m.width)
		m.body.SetHeight(max(1, m.height-headerLines-5-seaGap(m.width, m.height)))
		m.body.SetContent(m.content())
		m.body.SetYOffset(offset)
		return
	}
	text, line := m.list()
	m.body.SetWidth(m.listWidth())
	m.body.SetHeight(max(1, m.height-headerLines-3-seaGap(m.width, m.height)))
	m.body.SetContent(text)
	switch height := m.body.Height(); {
	case line-1 < offset:
		offset = max(0, line-1) // the line above can be the name of the domain
	case line+m.rowHeight() > offset+height:
		offset = line + min(height, m.rowHeight()) - height
	}
	m.body.SetYOffset(offset)
}

// list renders one line for each task, and says which line is the selected one.
func (m resultsModel) list() (text string, selected int) {
	var lines []string
	place := 0
	for i, d := range m.domains {
		if i > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, d.title())
		for _, t := range d.tasks {
			edge := " "
			if place == m.selected {
				edge, selected = themedAccent(m.exam.ID, m.appearance, m.style != "light").Render("▌"), len(lines)
			}
			mark, note := scoreOf(resultOf(m.exam, t), t.Minutes)
			title := t.Title
			if title == "" {
				title = t.ID
			}
			rows := []string{edge + " " + mark + " " + bold.Render(title)}
			if m.rowHeight() > 1 {
				rows = append(rows, "    "+faint.Render(t.ID)+" · "+note)
			} else {
				rows[0] += faint.Render(" · " + t.ID)
			}
			for _, row := range rows {
				row = ansi.Truncate(row, m.listWidth(), "…")
				if place == m.selected {
					row = paint(selectionSurface(m.appearance, m.style != "light").Width(m.listWidth()), row)
				}
				lines = append(lines, row)
			}
			place++
		}
	}
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, m.listWidth(), "…")
	}
	return strings.Join(lines, "\n"), selected
}

func (m resultsModel) rowHeight() int {
	if m.height >= 20 {
		return 2
	}
	return 1
}

// listWidth is the space for the list. It is all of it when the terminal has no
// room for the checks of the selected task.
func (m resultsModel) listWidth() int {
	if m.width >= 110 && m.height >= 18 {
		return m.width - 43
	}
	return max(1, m.width)
}

// checks renders the results of the selected task.
func (m resultsModel) checks(width int) string {
	t := m.tasks[m.selected]
	r := resultOf(m.exam, t)
	var b strings.Builder
	b.WriteString(bold.Render(t.Title) + "\n\n")
	switch {
	case !r.Started:
		b.WriteString("You did not open this task.\n")
	case len(r.Results) == 0:
		b.WriteString("There are no results for this task.\n")
	default:
		got, total := state.Score(r.Results)
		fmt.Fprintf(&b, "%s\n\n", bold.Render(fmt.Sprintf("%d of %d points", got, total)))
		for _, passed := range []bool{false, true} {
			var group []state.Result
			for _, check := range r.Results {
				if check.Passed == passed {
					group = append(group, check)
				}
			}
			writeChecks(&b, group)
		}
	}
	b.WriteString("\n" + faint.Render("Do it again, with your own clock:") + "\nseatrials start " + t.ID)
	return box(width).Render(b.String())
}

func (m resultsModel) content() string {
	t := m.tasks[m.selected]
	switch m.tab {
	case resultTask:
		return Statement(t, m.style, m.width)
	case resultSolution:
		return Markdown(t.Explanation, m.style, m.width)
	}
	return m.checks(m.width)
}

func (m resultsModel) View() tea.View {
	cut := func(s string) string { return ansi.Truncate(s, max(1, m.width), "…") }
	line := faint.Render(strings.Repeat("─", max(0, m.width)))
	key := func(k, text string) string { return cyan.Render(k) + faint.Render(" "+text) }
	space := m.width - brandSpace(m.width, m.height)
	verdict, colour := "NOT PASSED", red
	if m.exam.Passed() {
		verdict, colour = "PASSED", green
	}
	title := themedAccent(m.exam.ID, m.appearance, m.style != "light").Bold(true).Render(strings.ToUpper(m.exam.ID)) + " · " + bold.Render("Mock exam results") + "  " + colour.Bold(true).Render(verdict)
	if space < 55 {
		title = bold.Render(strings.ToUpper(m.exam.ID)+" results") + " · " + colour.Bold(true).Render(verdict)
	}
	score := colour.Bold(true).Render(fmt.Sprintf("%d%%", m.exam.Score())) + faint.Render(fmt.Sprintf(" · %d%% to pass", m.exam.Pass))
	if space >= 65 {
		score += "  " + Bar(float64(m.exam.Score())/100, 16, colour)
	}
	clock := faint.Render(fmt.Sprintf("Time %s / %s · %d of %d tasks opened", duration(m.exam.Used(nil, time.Time{})), duration(m.exam.Limit()), m.exam.Started(), len(m.exam.Tasks)))
	keys := []string{key("↑↓", "choose"), key("enter", "checks and solution"), key("q", "close")}
	body, bar := m.body.View(), ""
	if m.open {
		t := m.tasks[m.selected]
		mark, note := scoreOf(resultOf(m.exam, t), t.Minutes)
		title, score, clock = bold.Render(t.Title)+faint.Render(" · "+t.ID), mark+" "+note, faint.Render(fmt.Sprintf("Task %d of %d · %s", m.selected+1, len(m.tasks), t.Domain))
		bar = " "
		for i, name := range [resultTabs]string{"1 Checks", "2 Task", "3 Solution"} {
			s := lipgloss.NewStyle()
			if i == m.tab {
				s = cyan.Bold(true).Reverse(true)
			}
			bar += s.Render(" "+name+" ") + "  "
		}
		bar = cut(bar) + "\n\n"
		keys = []string{key("1-3", "tabs")}
		if m.selected > 0 {
			keys = append(keys, key("p", "prev"))
		}
		if m.selected < len(m.tasks)-1 {
			keys = append(keys, key("n", "next"))
		}
		keys = append(keys, key("q", "back to the results"))
	} else if width := m.width - m.listWidth() - 3; width > 0 && len(m.tasks) > 0 {
		body = beside(body, m.checks(min(width, 70)), m.body.Height())
	}
	help := strings.Join(keys, "   ")
	if !m.body.AtBottom() {
		help += "   " + yellow.Render("↓ more below")
	}
	v := tea.NewView(branded(m.width, m.height, title, score, clock) + "\n" +
		seaLine(m.width, m.height, themedAccent(m.exam.ID, m.appearance, m.style != "light")) + "\n" + strings.Repeat("\n", seaGap(m.width, m.height)) + bar + body + "\n" + line + "\n" + cut("  "+help))
	v.AltScreen = true
	v.WindowTitle = "Sea Trials"
	return v
}
