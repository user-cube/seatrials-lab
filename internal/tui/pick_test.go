package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

func TestPick(t *testing.T) {
	exam := &task.Exam{ID: "one", Name: "ONE", Title: "First exam", Domains: map[string]int{"Networking": 40, "Storage": 60}}
	var all []*task.Task
	for i := range 12 {
		domain := "Networking"
		if i > 5 {
			domain = "Storage"
		}
		all = append(all, &task.Task{ID: fmt.Sprintf("task-%02d", i), Exam: exam, Title: "T", Domain: domain, Minutes: 5})
	}
	solved := state.Best{Points: 1, Total: 1}
	finished := time.Now()

	for name, c := range map[string]struct {
		st   state.State
		want int
	}{
		"nothing done":                 {state.State{}, 0},
		"the first not solved":         {state.State{Best: map[string]state.Best{"task-00": solved}}, 1},
		"the task in progress":         {state.State{Task: &state.Attempt{ID: "task-04"}}, 4},
		"the next after a solved task": {state.State{Task: &state.Attempt{ID: "task-04", FinishedAt: &finished}, Best: map[string]state.Best{"task-04": solved}}, 5},
		"around the end":               {state.State{Task: &state.Attempt{ID: "task-11", FinishedAt: &finished}, Best: map[string]state.Best{"task-11": solved}}, 0},
		"a task of another exam":       {state.State{Task: &state.Attempt{ID: "other"}}, 0},
	} {
		if got := newPick(all, &c.st).selected; got != c.want {
			t.Errorf("%s: selects %d, want %d", name, got, c.want)
		}
	}

	var m tea.Model = newPick(all, &state.State{Task: &state.Attempt{ID: "task-01"}})
	press := func(keys ...rune) (cmd tea.Cmd) {
		for _, k := range keys {
			m, cmd = m.Update(tea.KeyPressMsg{Code: k})
		}
		return cmd
	}
	// The selected task always shows, also when the list is longer than the screen.
	shows := func(want ...string) {
		t.Helper()
		out := ansi.Strip(m.View().Content)
		if n := strings.Count(out, "\n") + 1; n != 14 {
			t.Errorf("the view has %d lines, not 14", n)
		}
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("%q is missing in:\n%s", w, out)
			}
		}
	}
	m, _ = m.Update(tea.WindowSizeMsg{Width: 64, Height: 14})
	shows("ONE  First exam", "0 of 12 tasks solved", "▌ ▶ task-01   5 min  T · in progress", "enter continue")
	press(tea.KeyDown)
	shows("▌ ○ task-02   5 min", "enter start")
	for i := 3; i < 12; i++ {
		press(tea.KeyDown)
		shows(fmt.Sprintf("▌ ○ task-%02d", i))
	}
	press(tea.KeyDown)
	shows("▌ ○ task-11")
	for i := 10; i >= 0; i-- {
		press(tea.KeyUp)
		mark := "○"
		if i == 1 {
			mark = "▶" // the task in progress
		}
		shows(fmt.Sprintf("▌ %s task-%02d", mark, i))
	}
	press(tea.KeyUp)
	shows("Networking 40% of the exam", "▌ ○ task-00")

	if cmd := press(tea.KeyDown, tea.KeyEnter); cmd == nil || !m.(pickModel).chosen || m.(pickModel).selected != 1 {
		t.Errorf("enter does not choose task-01: %+v", m)
	}
	m = newPick(all, &state.State{})
	if cmd := press(tea.KeyEscape); cmd == nil || m.(pickModel).chosen {
		t.Error("esc does not close the list")
	}

	// With more room, the details show next to the list.
	m = newPick(all, &state.State{Best: map[string]state.Best{"task-00": solved}})
	m, _ = m.Update(tea.WindowSizeMsg{Width: 66, Height: 14})
	shows("▌ ○ task-01   5 min", "│ T", "Networking 40%   ", "Time    5 minutes", "Best    not done yet")
	press(tea.KeyUp)
	shows("Best    solved in 00:00")
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 14})
	shows("task-00   5 min  T · solved in 00:00", "│ T")

	// Tab goes to the first task of the next domain, and around the end.
	press(tea.KeyTab)
	shows("▌ ○ task-06", "Storage 60%")
	press(tea.KeyTab)
	shows("▌ ✓ task-00")

	// The filter finds the words in any order, and its letters are not keys.
	write := func(text string) {
		for _, r := range text {
			m, _ = m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		}
	}
	write("/STORAGE 7")
	shows("/ STORAGE 7", "1 of 12 tasks", "▌ ○ task-07", "enter keep the filter")
	write("q")
	shows("No task has this text.", "0 of 12 tasks")
	press(tea.KeyDown, tea.KeyTab)
	press(tea.KeyBackspace, tea.KeyEnter)
	shows("▌ ○ task-07", "enter start")
	press(tea.KeyEscape)
	shows("▌ ○ task-07", "1 of 12 tasks solved")
	write("/zzz")
	press(tea.KeyEnter)
	if cmd := press(tea.KeyEnter); cmd != nil || m.(pickModel).chosen {
		t.Error("enter chooses a task from an empty list")
	}
}
