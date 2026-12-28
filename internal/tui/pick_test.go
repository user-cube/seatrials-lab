package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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
		all = append(all, &task.Task{ID: fmt.Sprintf("task-%02d", i), Exam: exam, Title: fmt.Sprintf("Task %02d", i), Domain: domain, Minutes: 5})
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
	shows("ONE  First exam", "0 of 12 tasks solved", "▌ ▶ Task 01", "5 min", "enter continue")
	press(tea.KeyDown)
	shows("▌ ○ Task 02", "enter start")
	for i := 3; i < 12; i++ {
		press(tea.KeyDown)
		shows(fmt.Sprintf("▌ ○ Task %02d", i))
	}
	press(tea.KeyDown)
	shows("▌ ○ Task 11")
	for i := 10; i >= 0; i-- {
		press(tea.KeyUp)
		mark := "○"
		if i == 1 {
			mark = "▶" // the task in progress
		}
		shows(fmt.Sprintf("▌ %s Task %02d", mark, i))
	}
	press(tea.KeyUp)
	shows("Networking · 40% · 0/6 solved", "▌ ○ Task 00")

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
	shows("▌ ○ Task 01", "Networking · 40% · 1/6 solved")
	press(tea.KeyUp)
	shows("▌ ✓ Task 00")
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 14})
	shows("▌ ✓ Task 00", "TASK PREVIEW", "│ Task 00", "Best    solved in 00:00")

	// Tab goes to the first task of the next domain, and around the end.
	press(tea.KeyTab)
	shows("▌ ○ Task 06", "Storage · 60%")
	press(tea.KeyTab)
	shows("▌ ✓ Task 00")

	// The filter finds the words in any order, and its letters are not keys.
	write := func(text string) {
		for _, r := range text {
			m, _ = m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		}
	}
	write("/STORAGE 7")
	shows("/ STORAGE 7", "1 of 12 tasks", "▌ ○ Task 07", "enter keep the filter")
	write("q")
	shows("No task has this text.", "0 of 12 tasks")
	press(tea.KeyDown, tea.KeyTab)
	press(tea.KeyBackspace, tea.KeyEnter)
	shows("▌ ○ Task 07", "enter start")
	press(tea.KeyEscape)
	shows("▌ ○ Task 07", "1 of 12 tasks solved")
	write("/zzz")
	press(tea.KeyEnter)
	if cmd := press(tea.KeyEnter); cmd != nil || m.(pickModel).chosen {
		t.Error("enter chooses a task from an empty list")
	}
}

func TestPickResponsiveTitles(t *testing.T) {
	e := &task.Exam{ID: "cka", Name: "CKA", Title: "Kubernetes Administrator", Domains: map[string]int{"Networking": 40}}
	var all []*task.Task
	for i := range 15 {
		all = append(all, &task.Task{ID: fmt.Sprintf("internal-identifier-%02d", i), Title: fmt.Sprintf("Repair deployment %02d — a long title for a narrow terminal", i), Exam: e, Domain: "Networking", Minutes: 15})
	}
	for _, size := range [][2]int{{24, 8}, {40, 14}, {80, 24}, {100, 24}, {140, 40}} {
		for _, theme := range themeIDs() {
			m := newPick(all, &state.State{})
			m.width, m.height, m.appearance, m.dark = size[0], size[1], theme, theme.dark(true)
			m.layout()
			for range len(all) {
				out := ansi.Strip(m.View().Content)
				if lipgloss.Height(out) != size[1] {
					t.Errorf("%v: wrong height", size)
				}
				for _, line := range strings.Split(out, "\n") {
					if lipgloss.Width(line) > size[0] {
						t.Errorf("%v: overflow %q", size, line)
					}
				}
				want := fmt.Sprintf("▌ ○ Repair deployment %02d", m.selected)
				if size[0] < 40 {
					want = "▌ ○ Repair depl"
				}
				if !strings.Contains(out, want) {
					t.Errorf("%v: selected title missing:\n%s", size, out)
				}
				if size[0] >= 100 && !strings.Contains(out, "TASK PREVIEW") {
					t.Error("details missing")
				}
				next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
				m = next.(pickModel)
			}
		}
	}
	m := newPick(nil, &state.State{})
	m.width, m.height = 40, 14
	m.layout()
	if !strings.Contains(ansi.Strip(m.View().Content), "No task has this text") {
		t.Error("empty list is not explained")
	}
}
