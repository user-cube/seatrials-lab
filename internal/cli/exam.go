package cli

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/internal/tui"
)

// mockExam starts a mock exam with n tasks, or continues the one in progress.
func mockExam(cmd *cobra.Command, exam string, n int, oneWay, yes bool) error {
	if !interactive() {
		return errors.New("the mock exam needs a terminal")
	}
	l, err := newLab()
	if err != nil {
		return err
	}
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if st.Exam.Running() && st.Exam.ID == exam {
		if cmd.Flags().Changed("tasks") || cmd.Flags().Changed("one-way") {
			return errors.New("a mock exam is in progress: continue it without --tasks and --one-way")
		}
		return runExam(cmd)
	}
	some, err := task.Of(l.Tasks, exam)
	if err != nil {
		return err
	}
	some = task.ForExam(some)
	if n < 1 || n > len(some) {
		return fmt.Errorf("--tasks must be from 1 to %d", len(some))
	}
	err = withLab(func(ctx context.Context, l *lab.Lab, _ []string) error {
		if err := confirmReplace(l, yes); err != nil {
			return err
		}
		e := lab.NewExam(task.Draw(some, n, rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))))
		e.OneWay = oneWay
		printStyled(tui.ExamIntro(some[0].Exam, e, st.Exam))
		if !yes {
			if err := confirm("Start the exam?"); err != nil {
				return err
			}
		}
		return l.BeginExam(ctx, e)
	})(cmd, nil)
	if err != nil {
		return err
	}
	return runExam(cmd)
}

// runExam goes from task to task until the exam ends or the user closes it. The
// state says what comes next, so it can stop at any point and continue.
func runExam(cmd *cobra.Command) error {
	for {
		l, err := newLab()
		if err != nil {
			return err
		}
		st, err := l.Store.Load()
		if err != nil {
			return err
		}
		e := st.Exam
		if !e.Running() {
			return printExam(cmd, l, e)
		}
		here := e.Place(st.Task)
		switch {
		case e.Marking:
			title := "Closing the exam"
			if left := lab.ToMark(e); left > 0 {
				title = fmt.Sprintf("The exam is over. Checking your work, %d to go", left)
			}
			err = changeExam(cmd, title, (*lab.Lab).MarkTask)
		case here >= 0 && here != e.At:
			title := fmt.Sprintf("Leaving task %d. The clock is stopped", here+1)
			err = changeExam(cmd, title, (*lab.Lab).LeaveTask)
		case here < 0 || e.Tasks[here].Kept:
			title := fmt.Sprintf("Preparing task %d of %d. The clock is stopped", e.At+1, len(e.Tasks))
			err = changeExam(cmd, title, (*lab.Lab).OpenTask)
		default:
			var closed bool
			if closed, err = showExam(cmd, l, st); closed {
				return err
			}
		}
		if err != nil {
			return err
		}
	}
}

// shellFor is the command of a shell that closes when the time of the exam is
// up, also with a program open in it. The view can not do it, because it stands
// still while the shell is open.
func shellFor(left time.Duration) []string {
	seconds := max(1, int(left.Seconds()))
	return []string{"timeout", "--foreground", "-s", "HUP", "-k", "5", strconv.Itoa(seconds), "bash", "--login"}
}

// showExam opens the view of the current task, and saves what the user chose.
func showExam(cmd *cobra.Command, l *lab.Lab, st *state.State) (closed bool, err error) {
	action, to, err := tui.ExamTask(cmd.Context(), tui.ExamOptions{
		Store: l.Store, Tasks: l.Tasks, Nodes: lab.Nodes,
		Shell: func(ctx context.Context, node string, left time.Duration) (*exec.Cmd, error) {
			return shellIn(ctx, l, node, shellFor(left)...)
		},
	}, st)
	if err != nil {
		return true, err
	}
	if action == tui.ExamLeave {
		return true, leave(cmd, true)
	}
	unlock, err := l.Store.Lock()
	if err != nil {
		return true, err
	}
	defer unlock()
	switch action {
	case tui.ExamGo:
		return false, l.GoTo(to)
	case tui.ExamTimeUp:
		fmt.Fprintln(os.Stderr, "The time is up.")
		return false, l.EndExam()
	case tui.ExamEnd:
		return false, l.EndExam()
	}
	if st, err = l.Store.Load(); err != nil {
		return true, err
	}
	clock := "The clock keeps running."
	if st.Exam.Running() && st.Exam.Waiting {
		clock = "The clock is stopped."
	}
	fmt.Fprintf(os.Stderr, "%s Continue the exam with: seatrials %s --exam\n", clock, st.Exam.ID)
	return true, nil
}

// changeExam runs work of the exam that needs the VMs.
func changeExam(cmd *cobra.Command, title string, work func(*lab.Lab, context.Context) error) error {
	return withLab(func(ctx context.Context, l *lab.Lab, _ []string) error {
		return live(ctx, l, title, false, func(ctx context.Context) error { return work(l, ctx) })
	})(cmd, nil)
}

func printExam(cmd *cobra.Command, l *lab.Lab, e *state.Exam) error {
	if e == nil {
		return errors.New("there is no mock exam in progress")
	}
	some, err := task.Of(l.Tasks, e.ID)
	if err != nil {
		return err
	}
	if interactive() {
		if err := tui.ExamResults(cmd.Context(), e, some); err != nil {
			return err
		}
	}
	// The report also stays in the terminal after the screen closes.
	printStyled(tui.ExamReport(e, some, width()), "\n")
	return nil
}

// examLeft says how much time an exam has, for the question before it is lost.
func examLeft(st *state.State) string {
	left := st.Exam.Limit() - st.Exam.Used(st.Task, time.Now())
	return fmt.Sprintf("task %d of %d, %d minutes left", st.Exam.At+1, len(st.Exam.Tasks), int(left.Minutes()))
}
