package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

func TestHome(t *testing.T) {
	one := &task.Exam{ID: "one", Name: "ONE", Title: "First exam"}
	two := &task.Exam{ID: "two", Name: "TWO", Title: "Second exam", Experimental: true}
	exams := []*task.Exam{one, two}
	all := []*task.Task{{ID: "a", Exam: one, Minutes: 8}, {ID: "b", Exam: one, Minutes: 8}, {ID: "c", Exam: two, Minutes: 8}}
	now := time.Now()
	doing := &state.Attempt{ID: "a", Exam: "one", StartedAt: now.Add(-5 * time.Minute)}
	mock := &state.Exam{ID: "two", Minutes: 60, At: 1, Tasks: make([]state.ExamTask, 3), Waiting: true}

	for name, c := range map[string]struct {
		st   state.State
		last *Choice
		want Choice
	}{
		"nothing done":                 {state.State{}, nil, Choice{HomeTutorial, ""}},
		"after the tutorial":           {state.State{Tutorial: true}, nil, Choice{HomeTasks, "one"}},
		"back from the tutorial":       {state.State{Tutorial: true}, &Choice{HomeTutorial, ""}, Choice{HomeTasks, "one"}},
		"the tutorial in progress":     {state.State{Task: &state.Attempt{ID: "tutorial", Exam: "tutorial", StartedAt: now}}, nil, Choice{HomeContinueTask, ""}},
		"a task in progress":           {state.State{Task: doing}, nil, Choice{HomeContinueTask, ""}},
		"a mock exam in progress":      {state.State{Task: doing, Exam: mock}, nil, Choice{HomeContinueExam, "two"}},
		"a mock exam that ended":       {state.State{Exam: &state.Exam{ID: "two", FinishedAt: &now}}, nil, Choice{HomeTasks, "one"}},
		"after a task of the second":   {state.State{Task: &state.Attempt{ID: "c", Exam: "two", FinishedAt: &now}}, nil, Choice{HomeTasks, "two"}},
		"back from an exam":            {state.State{Task: doing}, &Choice{HomeTasks, "two"}, Choice{HomeTasks, "two"}},
		"back from a mock exam":        {state.State{}, &Choice{HomeMock, "two"}, Choice{HomeMock, "two"}},
		"back from a solved task":      {state.State{Task: &state.Attempt{ID: "a", Exam: "one", FinishedAt: &now}}, &Choice{HomeContinueTask, ""}, Choice{HomeTasks, "one"}},
		"a task that no longer exists": {state.State{Task: &state.Attempt{ID: "old", StartedAt: now}}, nil, Choice{HomeTasks, "one"}},
	} {
		m := newHome(exams, all, &c.st, c.last)
		if got := m.choices()[m.selected]; got != c.want {
			t.Errorf("%s: selects %v, want %v", name, got, c.want)
		}
	}

	st := &state.State{Task: doing, Best: map[string]state.Best{"b": {Points: 1, Total: 1}},
		Open: &state.Open{Masters: 3, Workers: 1, Ready: true}}
	var m tea.Model = newHome(exams, all, st, nil)
	press := func(keys ...rune) (cmd tea.Cmd) {
		for _, k := range keys {
			m, cmd = m.Update(tea.KeyPressMsg{Code: k})
		}
		return cmd
	}
	shows := func(height int, want ...string) {
		t.Helper()
		out := ansi.Strip(m.View().Content)
		if n := strings.Count(out, "\n") + 1; n != height {
			t.Errorf("the view has %d lines, not %d", n, height)
		}
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("%q is missing in:\n%s", w, out)
			}
		}
	}
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	shows(30, "In progress", "▌ a ", "ONE · 05:0", "of 08:00", "1 of 2  First exam", "0 of 1  Second exam",
		"Experimental exams", "3 masters, 1 worker", "Surprise fault", "enter continue")

	// Each row shows when it is selected, also in a small terminal.
	m, _ = m.Update(tea.WindowSizeMsg{Width: 40, Height: 8})
	for _, row := range []string{"▌ ONE", "▌ TWO", "▌ Mock exam", "▌ Open lab", "▌ Surprise", "▌ Tutorial", "▌ Tutorial"} {
		press(tea.KeyDown)
		shows(8, row)
	}
	press(tea.KeyUp, tea.KeyUp, tea.KeyUp, tea.KeyEnter)
	shows(8, "▌ ONE", "q back")
	if press(tea.KeyEscape); m.(homeModel).mocks {
		t.Error("esc does not go back from the mock exams")
	}
	shows(8, "▌ Mock exam")
	press(tea.KeyEnter, tea.KeyDown)
	if cmd := press(tea.KeyEnter); cmd == nil || !m.(homeModel).chosen {
		t.Error("enter does not choose")
	}
	if got := m.(homeModel).choices()[m.(homeModel).selected]; got != (Choice{HomeMock, "two"}) {
		t.Errorf("chooses %v", got)
	}

	m = newHome(exams, all, st, nil)
	if cmd := press(tea.KeyEscape); cmd == nil || m.(homeModel).chosen || m.(homeModel).closed {
		t.Error("esc does not close the screen")
	}
}
