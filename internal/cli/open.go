package cli

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/tui"
)

func openCmd() *cobra.Command {
	want := state.Open{}
	var fresh, remove, list, yes bool
	var save, restore, forget string
	cmd := &cobra.Command{
		Use: "open", Short: "Start an open lab: your own number of nodes, without a task", Args: cobra.NoArgs,
		Long: "Start an open lab. You choose the number of nodes, and if they have a cluster or nothing at all.\n\n" +
			"Without flags, it starts the open lab that you have, as you left it. If there is none, it asks what you want.\n\n" +
			"Its VMs are not the ones of the tasks. A task stops them and does not delete them.\n\n" +
			"With --save, it keeps a copy of the lab as it is now, and --restore goes back to it, as many times as you want.",
		Example: "  seatrials open\n  seatrials open --masters 1 --workers 0\n  seatrials open --masters 3 --workers 2\n  seatrials open --empty\n  seatrials open --tools cks\n  seatrials open --tools falco,helm\n  seatrials open --kubernetes 1.36\n  seatrials open --save before-upgrade\n  seatrials open --restore before-upgrade",
	}
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		var err error
		if want.Tools, err = lab.ParseTools(want.Tools); err != nil {
			return err
		}
		if err := lab.ValidOpen(&want); err != nil {
			return err
		}
		if !want.Empty {
			if want.Version, err = lab.ParseVersion(want.Version); err != nil {
				return err
			}
		}
		shaped := cmd.Flags().Changed("masters") || cmd.Flags().Changed("workers") || cmd.Flags().Changed("empty") || cmd.Flags().Changed("tools") || cmd.Flags().Changed("kubernetes")
		alone := 0
		for _, used := range []bool{shaped || fresh, remove, list, cmd.Flags().Changed("save"), cmd.Flags().Changed("restore"), cmd.Flags().Changed("delete-save")} {
			if used {
				alone++
			}
		}
		if alone > 1 {
			return errors.New("--delete, --save, --restore, --saves and --delete-save go alone")
		}
		if list {
			return listSaves()
		}
		return withLab(func(ctx context.Context, l *lab.Lab, _ []string) error {
			switch {
			case remove:
				return deleteOpen(ctx, l, yes)
			case cmd.Flags().Changed("save"):
				return saveOpen(ctx, l, save, yes)
			case cmd.Flags().Changed("restore"):
				return restoreOpen(ctx, l, restore, yes)
			case cmd.Flags().Changed("delete-save"):
				return forgetSave(ctx, l, forget, yes)
			}
			return startOpen(ctx, l, &want, shaped, fresh, yes)
		})(cmd, nil)
	}
	cmd.Flags().IntVar(&want.Masters, "masters", 1, "number of control plane nodes: 1, 3 or 5")
	cmd.Flags().IntVar(&want.Workers, "workers", 1, "number of workers, from 0 to 10")
	cmd.Flags().BoolVar(&want.Empty, "empty", false, "clean machines, to create the cluster yourself")
	cmd.Flags().StringVar(&want.Tools, "tools", "", "also install tools: the ones of an exam, such as cks or capa, or a list of yours, such as falco,helm")
	cmd.Flags().StringVar(&want.Version, "kubernetes", "", "version of Kubernetes: "+strings.Join(lab.Versions, ", ")+" (default "+lab.K8sMinor+")")
	_ = cmd.RegisterFlagCompletionFunc("kubernetes", func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		return lab.Versions, cobra.ShellCompDirectiveNoFileComp
	})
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
	cmd.Flags().StringVar(&save, "save", "", "keep a copy of the open lab with this name")
	cmd.Flags().StringVar(&restore, "restore", "", "go back to the copy with this name")
	cmd.Flags().BoolVar(&list, "saves", false, "print the copies that you have")
	cmd.Flags().StringVar(&forget, "delete-save", "", "delete the copy with this name")
	for _, flag := range []string{"save", "restore", "delete-save"} {
		_ = cmd.RegisterFlagCompletionFunc(flag, func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
			names, _, _ := saves()
			return names, cobra.ShellCompDirectiveNoFileComp
		})
	}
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
	return finished(live(ctx, l, "Deleting your open lab", false, l.OpenDelete), "Your open lab is deleted.")
}

// saves reads the names of the saves, in order, and the state.
func saves() ([]string, *state.State, error) {
	l, err := newLab()
	if err != nil {
		return nil, nil, err
	}
	st, err := l.Store.Load()
	if err != nil {
		return nil, nil, err
	}
	return slices.Sorted(maps.Keys(st.Saves)), st, nil
}

func listSaves() error {
	names, st, err := saves()
	if err != nil {
		return err
	}
	if len(names) == 0 {
		fmt.Fprintln(os.Stderr, "There are no saves. To make one: seatrials open --save before-upgrade")
	}
	for _, n := range names {
		fmt.Printf("%-21s %s  %s\n", n, st.Saves[n].At.Local().Format("2006-01-02 15:04"), shape(&st.Saves[n].Open))
	}
	return nil
}

func saveOpen(ctx context.Context, l *lab.Lab, name string, yes bool) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if old := st.Saves[name]; old != nil && !yes {
		if err := confirm("Replace the save " + name + " of " + old.At.Local().Format("2006-01-02 15:04") + "?"); err != nil {
			return err
		}
	}
	err = live(ctx, l, "Saving your open lab", false, func(ctx context.Context) error { return l.OpenSave(ctx, name) })
	if err == nil {
		fmt.Fprintf(os.Stderr, "Saved. To go back to this moment: seatrials open --restore %s\n", name)
	}
	return err
}

func restoreOpen(ctx context.Context, l *lab.Lab, name string, yes bool) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if st.Exam.Running() {
		return errors.New("a mock exam is in progress: finish it before you start an open lab")
	}
	s, err := lab.SaveOf(st, name)
	if err != nil {
		return err
	}
	if st.Open != nil && !yes {
		if err := confirm("This puts the save " + name + " in the place of your open lab (" + shape(st.Open) + "), and deletes the work in it. Continue?"); err != nil {
			return err
		}
	}
	if err := live(ctx, l, "Restoring your open lab", false, func(ctx context.Context) error { return l.OpenRestore(ctx, name) }); err != nil {
		return err
	}
	printStyled(tui.OpenReport(&s.Open))
	return nil
}

func forgetSave(ctx context.Context, l *lab.Lab, name string, yes bool) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if _, err := lab.SaveOf(st, name); err != nil {
		return err
	}
	if !yes {
		if err := confirm("Delete the save " + name + "? You can not get it back."); err != nil {
			return err
		}
	}
	err = live(ctx, l, "Deleting the save", false, func(ctx context.Context) error { return l.OpenForget(ctx, name) })
	return finished(err, "The save "+name+" is deleted.")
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
