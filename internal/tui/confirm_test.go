package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

func TestTaskConfirmations(t *testing.T) {
	for _, action := range []string{ViewLeave, ViewAgain, ViewNext, askSolution} {
		for _, size := range [][2]int{{40, 8}, {60, 14}, {80, 24}, {120, 30}} {
			m := model{asking: action, width: size[0], height: size[1], next: &task.Task{ID: "next-task", Title: "Next task"}}
			out := ansi.Strip(m.View().Content)
			for _, want := range []string{" Cancel ", " y  ", "esc cancel"} {
				if !strings.Contains(out, want) {
					t.Errorf("%s %v: missing %q", action, size, want)
				}
			}
			if lipgloss.Height(out) != size[1] {
				t.Errorf("%s %v: wrong height", action, size)
			}
			for _, line := range strings.Split(out, "\n") {
				if lipgloss.Width(line) > size[0] {
					t.Errorf("%s %v: overflow %q", action, size, line)
				}
			}
			// The keys are next to the text, and not at the other end of the screen.
			before, _, _ := strings.Cut(out, " Cancel ")
			if _, after, _ := strings.Cut(before, "?"); strings.Count(after, "\n") > 8 {
				t.Errorf("%s %v: the keys are far from the question\n%s", action, size, out)
			}
			// A big terminal has a box in the middle.
			if size[0] >= 60 && size[1] >= 20 {
				for _, line := range strings.Split(out, "\n") {
					if left, _, found := strings.Cut(line, "╭"); found && lipgloss.Width(left) != (size[0]-min(size[0]-4, 76)+1)/2 && lipgloss.Width(left) != (size[0]-min(size[0]-4, 76))/2 {
						t.Errorf("%s %v: the box starts at %d", action, size, lipgloss.Width(left))
					}
				}
				if !strings.Contains(out, "╭") {
					t.Errorf("%s %v: no box", action, size)
				}
			}
			if action != askSolution {
				for _, want := range []string{"✓ Keep", "results", "open lab"} {
					if !strings.Contains(out, want) {
						t.Errorf("%s: missing consequence %q", action, want)
					}
				}
			}
			for _, key := range []rune{tea.KeyEnter, tea.KeyEscape, 'q', 'x', 'n'} {
				next, cmd := m.Update(tea.KeyPressMsg{Code: key})
				cancelled := next.(model)
				if cmd != nil || cancelled.asking != "" || cancelled.action != "" {
					t.Fatal("cancel triggered an action")
				}
			}
			if action != askSolution {
				next, cmd := m.Update(tea.KeyPressMsg{Code: 'y'})
				if cmd == nil || next.(model).action != action {
					t.Fatal("explicit confirmation did not accept")
				}
			}
		}
	}
}

// The arrows go from one button to the other, and Enter takes the chosen one.
func TestConfirmationButtons(t *testing.T) {
	right, left, tab, enter, space, down := tea.KeyPressMsg{Code: tea.KeyRight}, tea.KeyPressMsg{Code: tea.KeyLeft},
		tea.KeyPressMsg{Code: tea.KeyTab}, tea.KeyPressMsg{Code: tea.KeyEnter}, tea.KeyPressMsg{Code: tea.KeySpace}, tea.KeyPressMsg{Code: tea.KeyDown}
	for _, x := range []struct {
		keys   []tea.KeyPressMsg
		accept bool
	}{
		{[]tea.KeyPressMsg{enter}, false},
		{[]tea.KeyPressMsg{space}, false},
		{[]tea.KeyPressMsg{right, enter}, true},
		{[]tea.KeyPressMsg{right, right, space}, true},
		{[]tea.KeyPressMsg{down, enter}, false},
		{[]tea.KeyPressMsg{right, down, enter}, true},
		{[]tea.KeyPressMsg{right, left, enter}, false},
		{[]tea.KeyPressMsg{tab, enter}, true},
		{[]tea.KeyPressMsg{tab, tab, enter}, false},
		{[]tea.KeyPressMsg{right, {Code: tea.KeyEscape}}, false},
		{[]tea.KeyPressMsg{right, {Code: 'x'}}, false},
		{[]tea.KeyPressMsg{left, {Code: 'y'}}, true},
	} {
		var m tea.Model = model{asking: ViewLeave, width: 80, height: 24}
		for i, key := range x.keys {
			before := m.View().Content
			m, _ = m.Update(key)
			if i < len(x.keys)-1 {
				if m.(model).asking != ViewLeave || m.(model).action != "" {
					t.Fatalf("%v: key %d answered the question", x.keys, i)
				}
				if key == tab && m.View().Content == before {
					t.Errorf("%v: the chosen button looks the same", x.keys)
				}
			}
		}
		got := m.(model)
		if (got.action == ViewLeave) != x.accept || got.asking != "" || got.yes {
			t.Errorf("%v: action %q, asking %q, yes %v", x.keys, got.action, got.asking, got.yes)
		}
	}
}

func TestResultsSummaryAndFailureOrder(t *testing.T) {
	a := &state.Attempt{Results: []state.Result{
		{Name: "Already correct", Passed: true, Points: 3},
		{Name: "Needs repair", Points: 2, Expected: "3 replicas", Found: "1 replica"},
	}}
	out := ansi.Strip(Results(a, 80))
	for _, want := range []string{"1 of 2 checks passed · 3 of 5 points", "expected 3 replicas", "found    1 replica"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "1 of 2 checks passed") > strings.Index(out, "Needs repair") ||
		strings.Index(out, "Needs repair") > strings.Index(out, "Already correct") {
		t.Fatal("summary and failed checks must be first")
	}
	if strings.Contains(ansi.Strip(Results(&state.Attempt{}, 80)), "Task solved") {
		t.Fatal("empty results must not claim success")
	}
	now := time.Now()
	a.CheckedAt = &now
	m := model{attempt: a, checkErr: errors.New("node is unreachable")}
	out = ansi.Strip(m.checks(80))
	for _, want := range []string{"The check did not run", "validation error, not a failed task check", "Previous results — not updated", "node is unreachable"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}
