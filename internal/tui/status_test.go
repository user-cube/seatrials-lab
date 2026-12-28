package tui

import (
	"charm.land/lipgloss/v2"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/lima"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

func TestStatus(t *testing.T) {
	now := time.Now()
	x := &task.Task{ID: "demo", Minutes: 10, Exam: &task.Exam{ID: "cka", Name: "CKA"}}
	vms := func(status string, names ...string) (out []lima.VM) {
		for _, n := range names {
			out = append(out, lima.VM{Name: n, Status: status, Memory: 2 << 30})
		}
		return out
	}
	doing := &state.Attempt{ID: "demo", StartedAt: now.Add(-5 * time.Minute)}
	solved := &state.Attempt{ID: "demo", StartedAt: now, CheckedAt: &now, FinishedAt: &now, Results: []state.Result{{Points: 5, Passed: true}}}
	mock := &state.Exam{ID: "cka", Minutes: 60, At: 1, Tasks: []state.ExamTask{{ID: "a"}, {ID: "demo"}, {ID: "c"}}, Waiting: true}

	for name, c := range map[string]struct {
		st      state.State
		task    *task.Task
		m       lab.Machines
		has, no []string
	}{
		"nothing": {state.State{}, nil, lab.Machines{},
			[]string{"none in progress", "none yet", "choose what to do"}, []string{"Memory", "seatrials down"}},
		"a task": {state.State{Lab: "cluster", Task: doing}, x, lab.Machines{Tasks: vms("Running", "lab-cp", "lab-w1")},
			[]string{"demo · CKA · in progress", "05:00 of 10:00", "● lab-cp     running", "up to 4 GB", "seatrials view", "seatrials down"}, []string{"Score", "seatrials up"}},
		"a stopped lab": {state.State{Lab: "cluster", Task: solved}, x, lab.Machines{Tasks: vms("Stopped", "lab-cp")},
			[]string{"solved", "5 of 5 points", "○ lab-cp     stopped", "seatrials cka", "seatrials up"}, []string{"Memory", "seatrials down"}},
		"a mock exam": {state.State{Task: doing, Exam: mock}, x, lab.Machines{Tasks: vms("Running", "lab-cp")},
			[]string{"CKA · task 2 of 3", "left", "stopped", "seatrials cka --exam"}, []string{"demo", "Score", "seatrials view"}},
		"open labs": {state.State{Open: &state.Open{Masters: 1, Fault: &state.Fault{}}}, nil,
			lab.Machines{Open: vms("Running", "open-cp1"), Other: vms("Running", "base-node")},
			[]string{"● open-cp1", "● base-node", "broken on purpose", "seatrials break", "up to 4 GB"}, []string{"seatrials open"}},
		"a stopped open lab": {state.State{Open: &state.Open{Masters: 1}}, nil, lab.Machines{Open: vms("Stopped", "open-cp1")},
			[]string{"seatrials open"}, []string{"seatrials down"}},
	} {
		out := ansi.Strip(Status(&c.st, c.task, c.m, 100, now))
		for _, want := range c.has {
			if !strings.Contains(out, want) {
				t.Errorf("%s: %q is missing in:\n%s", name, want, out)
			}
		}
		for _, bad := range c.no {
			if strings.Contains(out, bad) {
				t.Errorf("%s: %q shows in:\n%s", name, bad, out)
			}
		}
	}
}

func TestStatusSectionsAndNarrowOutput(t *testing.T) {
	x := &task.Task{ID: "demo", Title: "Repair a workload with a long descriptive title", Minutes: 10, Exam: &task.Exam{ID: "cka", Name: "CKA"}}
	st := &state.State{Task: &state.Attempt{ID: "demo", StartedAt: time.Now()}}
	for _, width := range []int{40, 60, 80, 100} {
		out := ansi.Strip(Status(st, x, lab.Machines{}, width, time.Now()))
		for _, want := range []string{"Current session", "Virtual machines", "Next actions", "seatrials view"} {
			if !strings.Contains(out, want) {
				t.Errorf("%d: missing %q", width, want)
			}
		}
		for _, line := range strings.Split(out, "\n") {
			if lipgloss.Width(line) > width {
				t.Errorf("%d: line overflows: %q", width, line)
			}
		}
	}
}
