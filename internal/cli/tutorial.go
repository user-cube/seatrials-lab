package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/user-cube/seatrials-lab/internal/tui"
	"github.com/user-cube/seatrials-lab/internal/tutorial"
)

func tutorialCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "tutorial", Short: "Learn how the tool works, with a small task", Args: cobra.NoArgs,
		Long: "Learn how the tool works: a small task on real machines, with a note that says what to do next.\n\n" +
			"It does not count in your results. If you closed it in the middle, it continues.",
		RunE: func(cmd *cobra.Command, _ []string) error { return runTutorial(cmd, yes, false) },
	}
	yesFlag(cmd, &yes)
	return cmd
}

// runTutorial starts the tutorial, or continues it. With back, there is another
// screen behind it.
func runTutorial(cmd *cobra.Command, yes, back bool) error {
	l, err := newLab()
	if err != nil {
		return err
	}
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if interactive() && !st.Exam.Running() && st.Task != nil && st.Task.ID == tutorial.ID && st.Task.FinishedAt == nil {
		return showView(cmd, l, back)
	}
	return startTask(cmd, tutorial.ID, startOptions{exam: tutorial.ID, yes: yes, back: back, before: func() {
		if interactive() {
			fmt.Fprint(os.Stderr, tui.TutorialIntro(width()))
		}
	}})
}
