package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/user-cube/seatrials-lab/internal/fault"
	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/tui"
)

func breakCmd() *cobra.Command {
	var check, hint, solution, undo, yes bool
	var id string
	cmd := &cobra.Command{
		Use: "break", Short: "Break something in your open lab, for you to find and repair", Args: cobra.NoArgs,
		Long: "Break something in your open lab. The tool tells you only what you can see: you find the reason and repair it.\n\n" +
			"When something is already broken, it shows again what is wrong.",
		Example: "  seatrials break\n  seatrials break --check\n  seatrials break --hint\n  seatrials break --solution\n  seatrials break --undo",
	}
	cmd.RunE = withLab(func(ctx context.Context, l *lab.Lab, _ []string) error {
		st, err := l.Store.Load()
		if err != nil {
			return err
		}
		if st.Exam.Running() {
			return errors.New("a mock exam is in progress: finish it before you use your open lab")
		}
		switch {
		case check:
			return lookFault(ctx, l)
		case hint:
			return hintFault(l)
		case solution:
			return solveFault(l, yes)
		case undo:
			if err := live(ctx, l, "Repairing your open lab", false, l.OpenUndo); err != nil {
				return err
			}
			fmt.Fprintln(os.Stderr, "Your open lab works again.")
			return nil
		}
		return breakOpen(ctx, l, id, yes)
	})
	cmd.Flags().BoolVar(&check, "check", false, "say if it works now")
	cmd.Flags().BoolVar(&hint, "hint", false, "show one more hint")
	cmd.Flags().BoolVar(&solution, "solution", false, "explain the problem and how to repair it")
	cmd.Flags().BoolVar(&undo, "undo", false, "repair it for you")
	cmd.Flags().StringVar(&id, "id", "", "break this, for the tests of the tool")
	_ = cmd.Flags().MarkHidden("id")
	cmd.MarkFlagsMutuallyExclusive("check", "hint", "solution", "undo", "id")
	yesFlag(cmd, &yes)
	return cmd
}

func breakOpen(ctx context.Context, l *lab.Lab, id string, yes bool) error {
	f, now, err := l.Broken()
	if err != nil {
		return err
	}
	if f == nil {
		if !yes {
			if err := confirm("This breaks something in your open lab, until you repair it. Continue?"); err != nil {
				return err
			}
		}
		if err := live(ctx, l, "Breaking your open lab", false, func(ctx context.Context) error { return l.OpenBreak(ctx, id) }); err != nil {
			return err
		}
		if f, now, err = l.Broken(); err != nil {
			return err
		}
	}
	if now.Half {
		return lab.ErrHalfBroken
	}
	showFault(f, now)
	return nil
}

func showFault(f *fault.Fault, now *state.Fault) {
	text := "# Something is broken\n\n" + fault.Text(f.Symptom, now.Node) + "\n"
	for i, h := range f.Hints[:now.Hints] {
		text += fmt.Sprintf("\n**Hint %d.** %s\n", i+1, fault.Text(h, now.Node))
	}
	text += "\nWhen it works: `seatrials break --check`"
	if now.Hints < len(f.Hints) {
		text += "\n\nFor a hint: `seatrials break --hint`"
	} else {
		text += "\n\nFor the solution: `seatrials break --solution`"
	}
	printStyled(tui.Markdown(text, style(), width()))
}

func lookFault(ctx context.Context, l *lab.Lab) error {
	f, now, err := l.Broken()
	if err != nil {
		return err
	}
	if f == nil {
		return lab.ErrNotBroken
	}
	found, fixed := "", false
	err = live(ctx, l, "Checking", true, func(ctx context.Context) error {
		var err error
		found, fixed, err = l.OpenLook(ctx)
		return err
	})
	if err != nil {
		return err
	}
	if !fixed {
		fmt.Fprintf(os.Stderr, "Not yet: %s.\n", found)
		return errFailed
	}
	took := max(1, int(time.Since(now.At).Round(time.Minute).Minutes()))
	minutes := fmt.Sprintf("%d minutes", took)
	if took == 1 {
		minutes = "1 minute"
	}
	text := "# It works again\n\nYou repaired it in " + minutes + ".\n\n**The problem:** " + f.Title + ".\n\nFor the next one: `seatrials break`"
	printStyled(tui.Markdown(text, style(), width()))
	return nil
}

func hintFault(l *lab.Lab) error {
	if err := l.NextHint(); err != nil {
		return err
	}
	f, now, err := l.Broken()
	if err != nil {
		return err
	}
	showFault(f, now)
	return nil
}

func solveFault(l *lab.Lab, yes bool) error {
	f, now, err := l.Broken()
	if err != nil {
		return err
	}
	if f == nil {
		return lab.ErrNotBroken
	}
	if !yes {
		if err := confirm("You have not repaired it. Show the solution?"); err != nil {
			return err
		}
	}
	printStyled(tui.Markdown(fault.Text(f.Solution, now.Node), style(), width()))
	return nil
}
