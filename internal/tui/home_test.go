package tui

import (
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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
	shows(30, "Continue", "▌ a ", "ONE · 05:0", "of 08:00", "1/2 solved", "First exam", "0/1 solved", "Second exam",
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

func TestHomeLayout(t *testing.T) {
	e := &task.Exam{ID: "cka", Name: "CKA", Title: "Certified Kubernetes Administrator"}
	early := &task.Exam{ID: "cks", Name: "CKS", Title: "Certified Kubernetes Security Specialist", Experimental: true}
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	all := []*task.Task{{ID: "deploy", Title: "Troubleshoot a deployment with a very long title that must not overflow the terminal", Exam: e, Minutes: 15}}
	st := &state.State{Tutorial: true, Lab: "cluster", Task: &state.Attempt{
		ID: "deploy", Exam: "cka", StartedAt: now.Add(-6*time.Minute - 42*time.Second), CheckedAt: &now,
		Results: []state.Result{{Passed: true}, {Passed: true}, {}},
	}}
	for _, dark := range []bool{false, true} {
		for _, size := range [][2]int{{24, 8}, {40, 8}, {60, 19}, {80, 24}, {100, 30}, {116, 24}, {150, 40}} {
			m := newHome([]*task.Exam{e, early}, all, st, nil)
			m.now, m.dark = now, dark
			update, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			m = update.(homeModel)
			for range len(m.choices()) {
				out := ansi.Strip(m.View().Content)
				if h := lipgloss.Height(out); h != size[1] {
					t.Errorf("size %v: height %d", size, h)
				}
				for _, line := range strings.Split(out, "\n") {
					if w := lipgloss.Width(line); w > size[0] {
						t.Errorf("size %v: line width %d: %q", size, w, line)
					}
				}
				if !strings.Contains(out, "▌") {
					t.Errorf("size %v: focused row is not visible", size)
				}
				if size[0] >= 116 && !strings.Contains(out, "SESSION PREVIEW") {
					t.Errorf("size %v: preview is missing", size)
				}
				update, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
				m = update.(homeModel)
			}
		}
	}
	m := newHome([]*task.Exam{e, early}, all, st, nil)
	m.now = now
	update, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	out := ansi.Strip(update.View().Content)
	for _, want := range []string{"Troubleshoot a deployment", "06:42 of 15:00", "2/3 checks passed", "seatrials view"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing in:\n%s", want, out)
		}
	}

	st.Exam = &state.Exam{ID: "cka", Minutes: 60, At: 1, Tasks: make([]state.ExamTask, 3), Waiting: true}
	m = newHome([]*task.Exam{e, early}, all, st, nil)
	m.now, m.width, m.height = now, 120, 30
	m.layout()
	out = ansi.Strip(m.View().Content)
	for _, want := range []string{"CKA mock exam", "task 2 of 3", "the clock is stopped", "seatrials cka --exam"} {
		if !strings.Contains(out, want) {
			t.Errorf("mock resume: %q is missing in:\n%s", want, out)
		}
	}
}

func TestHomeBrand(t *testing.T) {
	mark := brandMark()
	if ansi.Strip(mark[0]) != "  ███  " || ansi.Strip(mark[1]) != "███ ███" {
		t.Fatal("brand must have one container above two others")
	}
	for _, row := range mark {
		if lipgloss.Width(row) != 7 {
			t.Fatal("brand rows must have the same width")
		}
	}
	e := &task.Exam{ID: "cka", Name: "CKA", Title: "Kubernetes Administrator"}
	for _, theme := range themeIDs() {
		for _, size := range [][2]int{{24, 8}, {40, 24}, {59, 24}, {60, 14}, {60, 15}, {80, 24}, {120, 30}} {
			m := newHome([]*task.Exam{e}, nil, &state.State{Tutorial: true}, nil)
			m.width, m.height = size[0], size[1]
			wrapped := appearanceModel{inner: m, theme: theme, saved: theme, width: size[0], height: size[1]}
			wrapped.syncTheme()
			out := wrapped.View().Content
			plain := ansi.Strip(out)
			wantMark := size[0] >= 60 && size[1] >= 15
			if strings.Contains(plain, "███ ███") != wantMark {
				t.Errorf("%s %v: unexpected logo visibility", theme, size)
			}
			if !strings.Contains(plain, "Sea Trials") || lipgloss.Height(plain) != size[1] {
				t.Errorf("%s %v: branding changed title or screen height", theme, size)
			}
			for _, line := range strings.Split(plain, "\n") {
				if lipgloss.Width(line) > size[0] {
					t.Errorf("%s %v: header overflows", theme, size)
				}
			}
			if wantMark {
				// A theme puts its own colours back after each block.
				out = regexp.MustCompile(`0;38;2;\d+;\d+;\d+;48;2;\d+;\d+;\d+m`).ReplaceAllString(out, "m")
				for _, row := range mark {
					if !strings.Contains(out, row) {
						t.Errorf("%s: logo colours or spacing changed", theme)
					}
				}
			}
		}
	}
}

// The mark is at the same place in every screen, and hides in a small terminal.
func TestBrandInEveryScreen(t *testing.T) {
	e, tasks := finishedExam()
	open, _ := examTest(t, false)
	for _, size := range [][2]int{{40, 24}, {60, 14}, {60, 15}, {70, 24}, {124, 32}} {
		width, height := size[0], size[1]
		exam := open(width)
		asking := model{asking: ViewLeave}
		theme := appearanceModel{inner: newHome([]*task.Exam{tasks[0].Exam}, nil, &state.State{Tutorial: true}, nil), choosing: true, width: width, height: height}
		for name, screen := range map[string]tea.Model{
			"home": theme.inner, "tasks": newPick(tasks, &state.State{}), "open": newOpenModel(state.Open{Masters: 1}, 32),
			"task": model{}, "confirmation": asking, "exam": exam, "results": newResults(e, tasks), "themes": theme,
		} {
			next, _ := screen.Update(tea.WindowSizeMsg{Width: width, Height: height})
			out := ansi.Strip(next.View().Content)
			lines := strings.Split(out, "\n")
			want := width >= 60 && height >= 15
			if got := strings.Contains(lines[0], "███") && strings.Contains(lines[1], "███ ███"); got != want {
				t.Errorf("%s %v: mark = %v, want %v\n%s", name, size, got, want, out)
			}
			for i, line := range lines[:len(lines)-1] {
				if strings.HasPrefix(line, "▁▂▃▂▁▂▃▂▁▂▃▂▁▂▃▂▁▂▃▂▁▂▃▂▁▂▃▂") && height >= 20 && strings.TrimSpace(lines[i+1]) != "" {
					t.Errorf("%s %v: no space under the waves\n%s", name, size, out)
				}
			}
			if len(lines) != height {
				t.Errorf("%s %v: %d lines", name, size, len(lines))
			}
			for _, line := range lines {
				if lipgloss.Width(line) > width {
					t.Errorf("%s %v: overflow %q", name, size, line)
				}
			}
		}
	}
}

func TestHomeSaysThereIsANewerVersion(t *testing.T) {
	exams, all := []*task.Exam{{ID: "cka", Name: "CKA", Title: "Administrator"}}, []*task.Task{{ID: "a", Exam: &task.Exam{ID: "cka"}}}
	brew := Release{"2.10.0", "brew upgrade user-cube/tap/seatrials"}
	for _, size := range [][2]int{{30, 10}, {40, 14}, {60, 15}, {80, 24}, {124, 32}} {
		var m tea.Model = newHome(exams, all, &state.State{}, nil)
		m, _ = m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m, _ = m.Update(releaseMsg{nil})
		before := ansi.Strip(m.View().Content)
		if strings.Contains(before, "is available") {
			t.Errorf("%v: a note without a newer version", size)
		}
		m, _ = m.Update(releaseMsg{&brew})
		after := ansi.Strip(m.View().Content)
		if !strings.Contains(after, "2.10.0") || size[0] >= 80 && !strings.Contains(after, brew.Command) {
			t.Errorf("%v: no note:\n%s", size, after)
		}
		// The menu does not move when the answer arrives.
		if strings.Count(after, "\n") != strings.Count(before, "\n") {
			t.Errorf("%v: the note moves the menu", size)
		}
		for _, line := range strings.Split(after, "\n") {
			if ansi.StringWidth(line) > size[0] {
				t.Errorf("%v: too wide: %q", size, line)
			}
		}
	}
}
