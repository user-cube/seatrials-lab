package tui

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/internal/tutorial"
)

func TestTutorial(t *testing.T) {
	x, err := tutorial.Load(lab.Nodes)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(solutionSteps(x.Explanation)); n != 2 {
		t.Errorf("the solution has %d steps, not 2", n)
	}
	store := state.Store{Dir: t.TempDir()}
	st := &state.State{Task: &state.Attempt{ID: tutorial.ID, Exam: tutorial.ID, StartedAt: time.Now()}}
	if err := store.Save(st); err != nil {
		t.Fatal(err)
	}
	m := model{store: store, style: "notty", now: time.Now(), check: func() {}, nodes: lab.Nodes,
		find:  func(*state.Attempt) (*task.Task, error) { return x, nil },
		shell: func(string) (*exec.Cmd, error) { return exec.Command("true"), nil }}
	m.load()
	send := func(msg tea.Msg) {
		next, _ := m.Update(msg)
		m = next.(model)
	}
	press := func(keys string) {
		for _, k := range keys {
			send(tea.KeyPressMsg{Code: k, Text: string(k)})
		}
	}
	height := 0
	shows := func(name, want string) {
		t.Helper()
		out := ansi.Strip(m.View().Content)
		if !strings.Contains(out, want) {
			t.Errorf("%s: %q is missing in:\n%s", name, want, out)
		}
		if n := strings.Count(out, "\n") + 1; n != height {
			t.Errorf("%s: the view has %d lines, not %d", name, n, height)
		}
	}
	check := func(passed bool) {
		var results []state.Result
		for _, c := range x.Checks {
			results = append(results, state.Result{Name: c.Name, Points: c.Points, Passed: passed})
		}
		st.Task.Record(results, time.Now())
		if err := store.Save(st); err != nil {
			t.Fatal(err)
		}
		press("c")
		send(doneMsg{})
	}

	for _, size := range [][2]int{{80, 24}, {160, 40}} {
		st.Task.CheckedAt, st.Task.FinishedAt, st.Task.Results = nil, nil, nil
		st.Task.StartedAt = st.Task.StartedAt.Add(time.Second)
		if err := store.Save(st); err != nil {
			t.Fatal(err)
		}
		send(tick(time.Now()))
		height = size[1]
		send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		shows("at the start", "Tutorial 1/5  Read the task")
		press("o1")
		send(closedMsg{})
		shows("a shell before the first check", "Tutorial 1/5")
		m.shelled = false
		check(false)
		shows("after a check", "Tutorial 2/5  Open the solution")
		press("3y")
		shows("with the solution", "Tutorial 3/5  Do the task")
		shows("with the solution", "kubectl scale deployment web -n shop --replicas=3")
		press("o1")
		send(closedMsg{})
		shows("after the shell", "Tutorial 4/5  Check your work")
		check(false)
		shows("still wrong", "Tutorial 4/5")
		check(true)
		shows("solved", "Tutorial 5/5  That is all")
	}

	m.task = &task.Task{ID: "demo", Exam: &task.Exam{ID: "cka"}}
	if m.coach() != "" {
		t.Error("a task of an exam shows the notes of the tutorial")
	}
}
