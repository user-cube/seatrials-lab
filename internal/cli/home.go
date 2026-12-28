package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/internal/tui"
	"github.com/user-cube/seatrials-lab/tasks"
)

// home shows what the user can do, and comes back after each choice until the
// user closes it.
func home(cmd *cobra.Command) error {
	exams, err := task.Exams(tasks.FS)
	if err != nil {
		return err
	}
	var choice *tui.Choice
	for {
		l, err := newLab()
		if err != nil {
			return err
		}
		st, err := l.Store.Load()
		if err != nil {
			return err
		}
		choice, err = tui.Home(cmd.Context(), exams, l.Tasks, st, choice, func() *tui.Release { return newerRelease(cmd.Context()) })
		if err != nil || choice == nil {
			return err
		}
		// These print what the user needs next, so the home screen does not
		// open again on top of it.
		last := false
		switch choice.Do {
		case tui.HomeContinueTask:
			err = showView(cmd, l, true)
		case tui.HomeTutorial:
			err = runTutorial(cmd, false, true)
		case tui.HomeTasks:
			err = pickTasks(cmd, choice.Exam, true)
		case tui.HomeContinueExam:
			last, err = true, runExam(cmd)
		case tui.HomeMock:
			last, err = true, mockExam(cmd, choice.Exam, mockTasks, false, false)
		case tui.HomeOpen:
			last, err = true, runCommand(cmd, openCmd())
		case tui.HomeLeave:
			err = leave(cmd, false)
		case tui.HomeBreak:
			last, err = true, runCommand(cmd, breakCmd())
		}
		// Without a yes to a question, the menu opens again.
		if last && err == nil || err != nil && !errors.Is(err, errFailed) {
			return err
		}
	}
}

// runCommand runs another command without flags.
func runCommand(cmd, other *cobra.Command) error {
	other.SetContext(cmd.Context())
	return other.RunE(other, nil)
}
