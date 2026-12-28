package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/progress"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/tasks"
)

// Export deterministic documentation screens through the actual TUI renderers.
// This creates no machines and never loads the user's state or preferences.
// SEATRIALS_DOCS_PREVIEW names the output JSON; see docs/images/README.md.
func TestExportDocsPreview(t *testing.T) {
	output := os.Getenv("SEATRIALS_DOCS_PREVIEW")
	if output == "" {
		t.Skip("documentation export only")
	}
	all, err := task.Load(tasks.FS, lab.Nodes)
	if err != nil {
		t.Fatal(err)
	}
	exams, err := task.Exams(tasks.FS)
	if err != nil {
		t.Fatal(err)
	}
	x := task.Find(all, "app-start", "cka")
	if x == nil {
		t.Fatal("documentation task missing")
	}
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	checked := now.Add(-15 * time.Second)
	a := &state.Attempt{ID: x.ID, Exam: "cka", StartedAt: now.Add(-402 * time.Second), CheckedAt: &checked}
	for i, c := range x.Checks {
		r := state.Result{Name: c.Name, Points: c.Points, Expected: c.Expected, Passed: i < 2, Found: c.Expected}
		if i == 2 {
			r.Found = "0 of 1 Pods ready"
		}
		if i == 3 {
			r.Found = "a limit of 32Mi"
		}
		a.Results = append(a.Results, r)
	}
	st := &state.State{Tutorial: true, Lab: task.LabCluster, Task: a, Best: map[string]state.Best{}}
	cka, _ := task.Of(all, "cka")
	for i, t := range cka {
		if i < 8 {
			st.Best[t.ID] = state.Best{Points: t.Points(), Total: t.Points(), Seconds: 180}
		}
	}
	store := state.Store{Dir: t.TempDir()}
	if err := store.Save(st); err != nil {
		t.Fatal(err)
	}
	type screen struct {
		ID, Title, Theme, Content, Background, Text string
		Width, Height                               int
	}
	var screens []screen
	add := func(id, title string, theme appearance, inner tea.Model) {
		m := appearanceModel{inner: inner, theme: theme, saved: theme, terminalDark: true, width: 124, height: 32}
		m.syncTheme()
		updated, _ := m.inner.Update(tea.WindowSizeMsg{Width: 124, Height: 32})
		m.inner = updated
		screens = append(screens, screen{id, title, theme.colours().label, m.View().Content, theme.colours().bg, theme.colours().fg, 124, 32})
	}
	for _, theme := range themeIDs() {
		home := newHome(exams, all, st, nil)
		home.now, home.dark = now, true
		add("menu-"+string(theme), "Home", theme, home)
		picker := newPick(cka, st)
		picker.dark = true
		add("list-"+string(theme), "Choose a task", theme, picker)
		m := model{store: store, style: "dark", now: now, body: viewport.New(), nodes: lab.Nodes, find: func(*state.Attempt) (*task.Task, error) { return x, nil }}
		m.load()
		add("task-"+string(theme), "Task and checks", theme, m)
		m.tab = tabChecks
		add("checks-"+string(theme), "Check results", theme, m)
		m.tab, m.asking = tabTask, ViewLeave
		add("confirm-"+string(theme), "Confirmation", theme, m)
		o := newOpenModel(state.Open{Masters: 3, Workers: 2, Tools: "helm,metrics-server"}, 32)
		o.dark = true
		add("open-"+string(theme), "Open lab", theme, o)
		mock := &state.Exam{ID: "cka", Minutes: 90, Pass: 66, At: 2}
		for i, t := range cka[:10] {
			r := state.ExamTask{ID: t.ID, Weight: 1, Started: i < 4, Seconds: 180}
			for _, c := range t.Checks {
				r.Results = append(r.Results, state.Result{Name: c.Name, Points: c.Points, Passed: i%3 != 0, Expected: c.Expected, Found: "not ready"})
			}
			mock.Tasks = append(mock.Tasks, r)
		}
		current := &state.Attempt{ID: mock.Tasks[2].ID, StartedAt: now.Add(-120 * time.Second)}
		em := newExam(state.Store{Dir: t.TempDir()}, cka, &state.State{Exam: mock, Task: current})
		em.now, em.style = now, "dark"
		add("exam-"+string(theme), "Mock exam", theme, em)
		mock.FinishedAt = &now
		rm := newResults(mock, cka)
		rm.style = "dark"
		add("results-"+string(theme), "Mock exam results", theme, rm)
		live := &liveModel{title: "Prepare your open lab", start: now.Add(-95 * time.Second), now: now, begun: now.Add(-20 * time.Second), current: 2, width: 124, height: 32, took: map[int]time.Duration{0: 25 * time.Second, 1: 50 * time.Second}, detail: "4 of 6 containers ready", done: 4, total: 6, shown: 1, landed: 2.5,
			steps: []progress.Step{{ID: "vm", Title: "Create machines", Estimate: 30 * time.Second}, {ID: "cluster", Title: "Configure Kubernetes", Estimate: time.Minute}, {ID: "ready", Title: "Wait for system workloads", Estimate: time.Minute, Containers: true}, {ID: "tools", Title: "Install tools", Estimate: time.Minute}}}
		add("progress-"+string(theme), "Environment setup", theme, live)
		h := appearanceModel{inner: home, theme: theme, saved: terminalTheme, terminalDark: true, choosing: true, width: 124, height: 32}
		for i, a := range themeIDs() {
			if a == theme {
				h.selected = i
			}
		}
		h.syncTheme()
		updated, _ := h.inner.Update(tea.WindowSizeMsg{Width: 124, Height: 32})
		h.inner = updated
		screens = append(screens, screen{"themes-" + string(theme), "Choose a theme", theme.colours().label, h.View().Content, theme.colours().bg, theme.colours().fg, 124, 32})
	}
	raw, err := json.Marshal(screens)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(output), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, raw, 0600); err != nil {
		t.Fatal(err)
	}
}
