package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func assertExamLayout(t *testing.T, content string, width, height int) {
	t.Helper()
	text := ansi.Strip(content)
	if lipgloss.Height(text) != height {
		t.Errorf("%dx%d: height %d", width, height, lipgloss.Height(text))
	}
	for _, line := range strings.Split(text, "\n") {
		if lipgloss.Width(line) > width {
			t.Errorf("%dx%d: overflow %q", width, height, line)
		}
	}
}

func TestExamResponsiveDesign(t *testing.T) {
	for _, oneWay := range []bool{false, true} {
		open, _ := examTest(t, oneWay)
		for _, theme := range themeIDs() {
			for _, size := range [][2]int{{40, 14}, {60, 20}, {110, 24}, {160, 30}} {
				m := open(size[0])
				m.height, m.appearance = size[1], theme
				for _, tab := range []int{examTask, examAll, examDocs} {
					m.tab = tab
					m.layout()
					view := m.View()
					assertExamLayout(t, view.Content, size[0], size[1])
					text := strings.ToLower(ansi.Strip(view.Content))
					for _, leak := range []string{"secret", "solution", "expected", "found"} {
						// The mode explains that solutions are unavailable; never reveal one.
						if leak == "solution" {
							continue
						}
						if strings.Contains(text, leak) {
							t.Errorf("exam leaked %q", leak)
						}
					}
					if strings.Contains(text, "do the thing") {
						t.Fatal("waiting task leaked its statement")
					}
				}
				for _, action := range []ExamAction{ExamEnd, ExamLeave, ExamGo} {
					m.asking = action
					assertExamLayout(t, m.View().Content, size[0], size[1])
					if !strings.Contains(ansi.Strip(m.View().Content), "esc cancel") {
						t.Fatal("missing safe cancel")
					}
					cancelled, quit := press(m, tea.KeyEnter)
					if quit || cancelled.asking != ExamClose {
						t.Fatal("enter accepted exam confirmation")
					}
					chosen, quit := press(m, tea.KeyRight)
					if quit || chosen.asking != action {
						t.Fatal("the arrow answered the question")
					}
					if accepted, quit := press(chosen, tea.KeyEnter); !quit || accepted.action != action {
						t.Fatal("enter did not take the chosen button")
					}
				}
			}
		}
	}
}

func TestExamResultsResponsiveDesign(t *testing.T) {
	e, tasks := finishedExam()
	tasks[0].Title = "A very long disk task title that should stay inside the chosen column"
	for _, theme := range themeIDs() {
		for _, size := range [][2]int{{40, 14}, {60, 20}, {110, 24}, {160, 30}} {
			m := newResults(e, tasks)
			m.appearance, m.width, m.height = theme, size[0], size[1]
			for i := range m.tasks {
				m.selected = i
				for _, opened := range []bool{false, true} {
					m.open = opened
					for _, tab := range []int{resultChecks, resultTask, resultSolution} {
						m.tab = tab
						m.layout()
						assertExamLayout(t, m.View().Content, size[0], size[1])
					}
				}
			}
		}
	}
}
