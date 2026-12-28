package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

func TestTaskViewResponsiveLayout(t *testing.T) {
	e := &task.Exam{ID: "cka", Name: "CKA", Docs: []task.Doc{{Name: "Kubernetes", URL: "https://kubernetes.io/docs/"}}}
	x := &task.Task{ID: "repair-deployment", Title: "Repair a deployment with a long title", Exam: e, Minutes: 15,
		Statement:   "Find the broken deployment.\n\n```sh\nkubectl get deployments --all-namespaces\n```",
		Explanation: "## Investigate\n\nCheck the deployment.\n\n## Repair\n\nFix it.",
		Checks:      []task.Check{{Name: "The deployment is healthy", Points: 5}}}
	now := time.Now()
	for _, size := range [][2]int{{40, 8}, {60, 14}, {80, 24}, {110, 24}, {120, 30}, {170, 24}} {
		for _, theme := range themeIDs() {
			store := state.Store{Dir: t.TempDir()}
			a := &state.Attempt{ID: x.ID, StartedAt: now.Add(-65 * time.Second), CheckedAt: &now,
				Results: []state.Result{{Name: "The deployment is healthy", Points: 5, Expected: "3 replicas", Found: "1 replica"}}}
			if err := store.Save(&state.State{Task: a}); err != nil {
				t.Fatal(err)
			}
			m := model{store: store, style: "notty", now: now, appearance: theme, find: func(*state.Attempt) (*task.Task, error) { return x, nil }}
			m.load()
			m.width, m.height = size[0], size[1]
			m.layout()
			for _, tab := range []int{tabTask, tabChecks, tabDocs, tabSolution} {
				m.show(tab)
				out := ansi.Strip(m.View().Content)
				if h := lipgloss.Height(out); h != size[1] {
					t.Errorf("%s %v tab %d: height %d", theme, size, tab, h)
				}
				for _, line := range strings.Split(out, "\n") {
					if lipgloss.Width(line) > size[0] {
						t.Errorf("%s %v: overflow %q", theme, size, line)
					}
				}
				if size[0] >= 110 && size[1] >= 18 && tab != tabChecks && m.sideWidth() < 36 {
					t.Error("missing checks panel")
				}
			}
			m.show(tabTask)
			next, _ := m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
			m = next.(model)
			if !m.help || !strings.Contains(ansi.Strip(m.View().Content), "Keyboard shortcuts") || m.sideWidth() != 0 {
				t.Error("help did not open")
			}
			next, _ = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
			m = next.(model)
			if m.help || m.asking != "" {
				t.Error("closing help triggered a task action")
			}
		}
	}
}
