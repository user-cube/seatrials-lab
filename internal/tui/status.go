package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/lima"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/internal/tutorial"
)

// Status renders the work in progress, the VMs, and the commands that make
// sense now. The task is the current one, or nil. In a mock exam it is the one
// that the user is at, and only its exam shows.
func Status(st *state.State, t *task.Task, m lab.Machines, width int, now time.Time) string {
	bar := min(32, max(10, width-46))
	out, next := "\n  "+bold.Render("Sea Trials / Status")+"\n\n  "+bold.Render("Current session")+"\n", [][2]string{}
	line := func(name, text string) {
		out += lipgloss.NewStyle().Width(max(1, width-2)).MarginLeft(2).Render(faint.Render(fmt.Sprintf("%-10s", name))+text) + "\n"
	}

	switch {
	case st.Exam.Running():
		name := st.Exam.ID
		if t != nil {
			name = t.Exam.Name
		}
		clock := ExamTime(st.Exam, st.Task, now, bar)
		if st.Exam.Waiting {
			clock += faint.Render("  stopped")
		}
		line("Mock exam", bold.Render(name)+faint.Render(fmt.Sprintf(" · task %d of %d", st.Exam.At+1, len(st.Exam.Tasks))))
		line("Time", clock)
		next = append(next, [2]string{"seatrials " + st.Exam.ID + " --exam", "continue the mock exam"})
	case st.Task != nil && t != nil:
		word := cyan.Render("in progress")
		if st.Task.FinishedAt != nil {
			word = green.Render("solved")
			choose := "seatrials " + t.Exam.ID
			if tutorial.Is(t) {
				choose = "seatrials"
			}
			next = append(next, [2]string{choose, "choose the next task"})
		} else {
			next = append(next, [2]string{"seatrials view", "continue the task"})
		}
		line("Task", bold.Render(t.ID)+faint.Render(" · "+t.Exam.Name+" · ")+word)
		if t.Title != "" {
			line("Title", bold.Render(t.Title))
		}
		line("Time", TimeBar(st.Task, t.Minutes, bar, now))
		if st.Task.CheckedAt != nil {
			line("Score", ScoreBar(st.Task.Results, bar))
		}
	default:
		line("Task", faint.Render("none in progress"))
		next = append(next, [2]string{"seatrials", "choose what to do"})
	}
	out += "\n  " + bold.Render("Virtual machines") + "\n"

	machines := func(name string, vms []lima.VM) (running bool) {
		for _, vm := range vms {
			mark, status := faint.Render("○"), faint.Render(strings.ToLower(vm.Status))
			if vm.Status == lab.Running {
				mark, status, running = green.Render("●"), "running", true
			}
			line(name, mark+" "+fmt.Sprintf("%-10s", vm.Name)+" "+status)
			name = ""
		}
		return running
	}
	running := machines("Lab", m.Tasks)
	if len(m.Tasks) > 0 && !running && (st.Task != nil || st.Lab != "") && !st.Exam.Running() {
		next = append(next, [2]string{"seatrials up", "start the lab again, with your work"})
	}
	leave := len(m.Tasks) > 0
	open := machines("Open lab", m.Open)
	if len(m.Open) > 0 && !open && !st.Exam.Running() {
		next = append(next, [2]string{"seatrials open", "start your open lab again"})
	}
	if open && st.Open != nil && st.Open.Fault != nil {
		line("", yellow.Render("something is broken on purpose"))
		next = append(next, [2]string{"seatrials break", "see what is broken"})
	}
	other := machines("Other", m.Other)
	if len(m.Tasks)+len(m.Open)+len(m.Other) == 0 {
		line("Machines", faint.Render("none yet"))
	}
	if running || open || other {
		line("Memory", fmt.Sprintf("up to %.0f GB", m.Memory()))
		next = append(next, [2]string{"seatrials down", "stop the machines, and keep your work"})
	}

	if leave {
		next = append(next, [2]string{"seatrials leave", "delete the machines of the tasks, and keep your results"})
	}

	wide := len(slices.MaxFunc(next, func(a, b [2]string) int { return len(a[0]) - len(b[0]) })[0])
	out += "\n  " + bold.Render("Next actions") + "\n"
	for _, n := range next {
		if width < 90 {
			out += "  " + cyan.Render(n[0]) + "\n" +
				lipgloss.NewStyle().Width(max(1, width-4)).MarginLeft(4).Render(faint.Render(n[1])) + "\n"
		} else {
			line("", cyan.Render(fmt.Sprintf("%-*s", wide, n[0]))+"  "+faint.Render(n[1]))
		}
	}
	return out + "\n"
}
