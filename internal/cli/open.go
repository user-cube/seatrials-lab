package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/tui"
)

func openCmd() *cobra.Command {
	want := state.Open{}
	var fresh, remove, yes bool
	cmd := &cobra.Command{
		Use: "open", Short: "Start an open lab: your own number of nodes, without a task", Args: cobra.NoArgs,
		Long: "Start an open lab. You choose the number of nodes, and if they have a cluster or nothing at all.\n\n" +
			"Without flags, it starts the open lab that you have, as you left it. If there is none, it asks what you want.\n\n" +
			"Its VMs are not the ones of the tasks. A task stops them and does not delete them.",
		Example: "  seatrials open\n  seatrials open --masters 1 --workers 0\n  seatrials open --masters 3 --workers 2\n  seatrials open --empty\n  seatrials open --tools cks\n  seatrials open --tools falco,helm",
	}
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		var err error
		if want.Tools, err = lab.ParseTools(want.Tools); err != nil {
			return err
		}
		if err := lab.ValidOpen(&want); err != nil {
			return err
		}
		shaped := cmd.Flags().Changed("masters") || cmd.Flags().Changed("workers") || cmd.Flags().Changed("empty") || cmd.Flags().Changed("tools")
		if remove && (shaped || fresh) {
			return errors.New("--delete goes alone")
		}
		return withLab(func(ctx context.Context, l *lab.Lab, _ []string) error {
			if remove {
				return deleteOpen(ctx, l, yes)
			}
			return startOpen(ctx, l, &want, shaped, fresh, yes)
		})(cmd, nil)
	}
	cmd.Flags().IntVar(&want.Masters, "masters", 1, "number of control plane nodes: 1, 3 or 5")
	cmd.Flags().IntVar(&want.Workers, "workers", 1, "number of workers, from 0 to 10")
	cmd.Flags().BoolVar(&want.Empty, "empty", false, "clean machines, to create the cluster yourself")
	cmd.Flags().StringVar(&want.Tools, "tools", "", "also install tools: the ones of an exam, such as cks, or a list of yours, such as falco,helm")
	_ = cmd.RegisterFlagCompletionFunc("tools", func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		var ids []string
		for _, t := range lab.Toolsets {
			ids = append(ids, t.Exams...)
		}
		for _, t := range lab.Tools {
			ids = append(ids, t.ID)
		}
		return ids, cobra.ShellCompDirectiveNoFileComp
	})
	cmd.Flags().BoolVar(&fresh, "new", false, "replace the open lab that you have with a clean one")
	cmd.Flags().BoolVar(&remove, "delete", false, "delete the open lab, and nothing else")
	yesFlag(cmd, &yes)
	return cmd
}

func startOpen(ctx context.Context, l *lab.Lab, want *state.Open, shaped, fresh, yes bool) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if st.Exam.Running() {
		return errors.New("a mock exam is in progress: finish it before you start an open lab")
	}
	whole, err := l.OpenWhole(ctx)
	if err != nil {
		return err
	}
	if whole && !fresh && (!shaped || st.Open.Same(want)) {
		if err := live(ctx, l, "Starting your open lab", false, l.OpenAgain); err != nil {
			return err
		}
		printStyled(tui.OpenReport(st.Open))
		return nil
	}

	host := lab.HostMemory()
	if !shaped {
		if whole {
			*want = *st.Open
		}
		if interactive() {
			if want, err = tui.OpenForm(ctx, *want, host); err != nil || want == nil {
				return err
			}
		}
	}
	if !yes {
		if whole {
			if err := confirm("This deletes your open lab (" + shape(st.Open) + ") and the work in it. Continue?"); err != nil {
				return err
			}
		}
		if lab.TooMuch(want, host) {
			if err := confirm(fmt.Sprintf("These VMs use up to %d GB of the %d GB of this computer, and it can get slow. Continue?", lab.OpenMemory(want), host)); err != nil {
				return err
			}
		}
	}
	err = live(ctx, l, "Creating your open lab", false, func(ctx context.Context) error {
		return l.OpenNew(ctx, want)
	})
	if err != nil {
		return err
	}
	printStyled(tui.OpenReport(want))
	return nil
}

func deleteOpen(ctx context.Context, l *lab.Lab, yes bool) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if st.Open == nil {
		fmt.Fprintln(os.Stderr, "There is no open lab.")
		return nil
	}
	if !yes {
		if err := confirm("Delete your open lab (" + shape(st.Open) + ") and the work in it?"); err != nil {
			return err
		}
	}
	return live(ctx, l, "Deleting your open lab", false, l.OpenDelete)
}

// shape describes an open lab, such as "3 masters, 1 worker".
func shape(o *state.Open) string {
	many := func(n int, name string) string {
		if n == 1 {
			return "1 " + name
		}
		return fmt.Sprintf("%d %ss", n, name)
	}
	text := many(o.Masters, "master") + ", " + many(o.Workers, "worker")
	if o.Tools != "" {
		text += ", " + lab.ToolNames(o.Tools)
	}
	return text
}
