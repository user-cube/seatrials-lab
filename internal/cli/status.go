package cli

import (
	"time"

	"github.com/spf13/cobra"

	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/internal/tui"
)

func statusCmd() *cobra.Command {
	return &cobra.Command{
		Use: "status", Short: "Show your task, the time and the machines that run", Args: cobra.NoArgs,
		Long:    "Show the current task or mock exam, virtual machines and suggested next commands.\n\nThis command does not start, stop or delete machines.",
		Example: "  seatrials status",
		RunE: func(cmd *cobra.Command, _ []string) error {
			l, err := newLab()
			if err != nil {
				return err
			}
			st, err := l.Store.Load()
			if err != nil {
				return err
			}
			machines, err := l.Machines(cmd.Context())
			if err != nil {
				return err
			}
			// A task that this version no longer has shows as none.
			var t *task.Task
			if st.Exam.Running() {
				if some, err := task.Of(l.Tasks, st.Exam.ID); err == nil {
					t = some[0]
				}
			} else if st.Task != nil {
				t, _ = l.Current(st.Task)
			}
			printStyled(tui.Status(st, t, machines, width(), time.Now()))
			return nil
		},
	}
}
