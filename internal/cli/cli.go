// Package cli holds the commands of the seatrials tool.
package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/user-cube/seatrials-lab/internal/export"
	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/lima"
	"github.com/user-cube/seatrials-lab/internal/progress"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/internal/tui"
	"github.com/user-cube/seatrials-lab/internal/tutorial"
	"github.com/user-cube/seatrials-lab/internal/update"
	"github.com/user-cube/seatrials-lab/tasks"
)

// errFailed ends the command with exit code 1 and no message.
var errFailed = errors.New("failed")

// Main runs the tool and returns its exit code.
func Main() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cmd := root()
	notice := newVersion(ctx, cmd)
	err := cmd.ExecuteContext(ctx)
	notice()
	var exit *exec.ExitError
	switch {
	case err == nil, errors.Is(err, tui.ErrClosed):
		return 0
	case errors.Is(err, errFailed):
	case ctx.Err() != nil || errors.Is(err, context.Canceled):
		fmt.Fprintln(os.Stderr, "Stopped.")
	case errors.As(err, &exit) && strings.HasPrefix(err.Error(), "exit status"):
		return exit.ExitCode()
	default:
		fmt.Fprint(os.Stderr, errorMessage(cmd, err))
	}
	return 1
}

// folder holds everything that the tool saves.
func folder() (string, error) {
	if dir := os.Getenv("SEATRIALS_HOME"); dir != "" {
		return filepath.Abs(dir)
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".seatrials"), err
}

func newLab() (*lab.Lab, error) {
	dir, err := folder()
	if err != nil {
		return nil, err
	}
	all, err := task.Load(tasks.FS, lab.Nodes)
	if err != nil {
		return nil, err
	}
	first, err := tutorial.Load(lab.Nodes)
	if err != nil {
		return nil, err
	}
	return &lab.Lab{
		Lima:  lima.Client{Home: filepath.Join(dir, "lima")},
		Store: state.Store{Dir: dir},
		Tasks: all, Tutorial: first,
		// Commands with long work replace this with a live view.
		Progress: &tui.Plain{Out: os.Stderr},
	}, nil
}

// withLab runs f while no other command can change the lab.
func withLab(f func(ctx context.Context, l *lab.Lab, args []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		l, err := newLab()
		if err != nil {
			return err
		}
		if err := l.Lima.Installed(cmd.Context()); err != nil {
			return err
		}
		unlock, err := l.Store.Lock()
		if err != nil {
			return err
		}
		defer unlock()
		return f(cmd.Context(), l, args)
	}
}

// live runs long work with a progress view, or with plain lines if the output
// is not a terminal.
func live(ctx context.Context, l *lab.Lab, title string, brief bool, work func(context.Context) error) error {
	if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stderr.Fd()) {
		return work(ctx)
	}
	return tui.Live(ctx, title, brief, func(ctx context.Context, r progress.Reporter) error {
		l.Progress = r
		return work(ctx)
	})
}

// finished says what a command did. The progress view leaves nothing in the
// terminal, so a command without other output needs it.
func finished(err error, text string) error {
	if err == nil {
		fmt.Fprintln(os.Stderr, text)
	}
	return err
}

// showView opens the view of the current task, and starts the next one if the
// user asks for it. A check from the view takes the lock only while it runs,
// like the check command. With back, there is another screen behind the view.
func showView(cmd *cobra.Command, l *lab.Lab, back bool) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if st.Exam.Running() {
		return lab.ErrExam
	}
	// exam is the one that the user chose the task from.
	exam := func(a *state.Attempt) string {
		if a.Exam != "" {
			return a.Exam
		}
		if t, err := l.Current(a); err == nil {
			return t.Exam.ID
		}
		return ""
	}
	action, next, err := tui.View(cmd.Context(), tui.ViewOptions{
		Store: l.Store, Find: l.Current, Back: back,
		Next: func(st *state.State) *task.Task {
			some, err := task.Of(l.Tasks, exam(st.Task))
			if err != nil {
				return nil
			}
			return tui.Next(some, st)
		},
		Nodes: lab.Nodes,
		Shell: func(ctx context.Context, node string) (*exec.Cmd, error) { return shellIn(ctx, l, node) },
		Check: func(ctx context.Context, r progress.Reporter) error {
			unlock, err := l.Store.Lock()
			if err != nil {
				return err
			}
			defer unlock()
			l.Progress = r
			if _, _, err := l.Check(ctx, true); err != nil {
				return err
			}
			return l.SyncKubeconfig(ctx)
		},
	})
	if err != nil || action == "" {
		return err
	}
	if action == tui.ViewLeave {
		return leave(cmd, true)
	}
	if st, err = l.Store.Load(); err != nil || st.Task == nil {
		return err
	}
	id := st.Task.ID
	if action == tui.ViewNext {
		id = next.ID
	}
	return startTask(cmd, id, startOptions{exam: exam(st.Task), back: back})
}

func root() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seatrials",
		Short: "Hands-on practice for the Kubernetes exams on local virtual machines",
		Long: "Hands-on practice for the Kubernetes exams on local virtual machines.\n\n" +
			"Without a command, it opens a menu with the exams, the mock exams and your open lab.",
		SilenceUsage:          true,
		SilenceErrors:         true,
		DisableFlagsInUseLine: true,
		Version:               currentVersion(),
		Example: "  seatrials tutorial           # learn the workflow\n" +
			"  seatrials cka                # choose a practice task\n" +
			"  seatrials cka --exam         # take a mock exam\n" +
			"  seatrials open               # configure your own lab\n" +
			"  seatrials status             # see your lab and next actions",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !interactive() {
				return cmd.Help()
			}
			return home(cmd)
		},
	}
	cmd.SetVersionTemplate("{{.Version}}\n")
	cmd.SetFlagErrorFunc(func(c *cobra.Command, err error) error { return &usageError{error: err, command: c.CommandPath()} })
	cmd.CompletionOptions.HiddenDefaultCmd = true
	// The help shows the commands in groups, in the order of this list.
	cobra.EnableCommandSorting = false
	group := func(id, title string, commands ...*cobra.Command) {
		cmd.AddGroup(&cobra.Group{ID: id, Title: title})
		for _, c := range commands {
			c.GroupID = id
		}
		cmd.AddCommand(commands...)
	}
	// Every exam has its own command. An error here shows in the commands that
	// read the tasks.
	var exams []*cobra.Command
	if all, err := task.Exams(tasks.FS); err == nil {
		for _, e := range all {
			exams = append(exams, examCmd(e))
		}
	}
	group("first", "The first time:", tutorialCmd())
	group("exams", "Exams, to choose a task or take a mock exam:", exams...)
	group("tasks", "Tasks:", listCmd(), startCmd(), viewCmd(), checkCmd(), solutionCmd(), resultsCmd())
	group("open", "Your own lab:", openCmd(), breakCmd())
	group("machines", "Virtual machines:", statusCmd(), sshCmd(), envCmd(), upCmd(), downCmd(), leaveCmd(), resetCmd(), deleteCmd())
	cmd.AddCommand(verifyCmd(), exportCmd(), versionCmd())
	for _, c := range cmd.Commands() {
		if c.Example != "" {
			continue
		}
		switch c.Name() {
		case "start":
			c.Example = "  seatrials list cka\n  seatrials start <task>\n  seatrials start <task> --no-tui"
		case "check":
			c.Example = "  seatrials check\n  seatrials solution"
		case "ssh":
			c.Example = "  seatrials ssh lab-cp\n  seatrials ssh open-cp1"
		case "down":
			c.Example = "  seatrials down\n  seatrials up"
		}
	}
	return cmd
}

// examCmd opens the tasks of one exam, to choose one.
func examCmd(e *task.Exam) *cobra.Command {
	var list, exam, oneWay, yes bool
	var count int
	short, note := e.Title, ""
	if e.Experimental {
		short += ", experimental"
		note = "This exam is experimental: it is at an early stage, and its tasks can contain several mistakes.\n\n"
	}
	cmd := &cobra.Command{
		Use: e.ID, Short: short, Args: cobra.NoArgs,
		Long: "Choose a task of the " + e.Title + " (" + e.Name + ") exam, and start it.\n\n" + note +
			"With --list, print the tasks with your best results.\n\n" +
			"With --exam, take a mock exam: several tasks with one clock, and a score at the end. " +
			"If one is in progress, it continues.",
		Example:     "  seatrials " + e.ID + "\n  seatrials " + e.ID + " --list\n  seatrials " + e.ID + " --exam",
		Annotations: map[string]string{examKey: e.ID},
		RunE: func(cmd *cobra.Command, _ []string) error {
			if exam {
				return mockExam(cmd, e.ID, count, oneWay, yes)
			}
			if cmd.Flags().Changed("tasks") || oneWay {
				return errors.New("--tasks and --one-way need --exam")
			}
			if list || !interactive() {
				return printList(e.ID)
			}
			return pickTasks(cmd, e.ID, false)
		},
	}
	cmd.Flags().BoolVarP(&list, "list", "l", false, "print the tasks and exit")
	cmd.Flags().BoolVar(&exam, "exam", false, "take a mock exam, or continue it")
	cmd.Flags().BoolVar(&oneWay, "one-way", false, "do not keep the VMs of a task that you leave: less disk space, but you can not go back to it")
	cmd.Flags().IntVar(&count, "tasks", mockTasks, "number of tasks of the mock exam")
	yesFlag(cmd, &yes)
	cmd.MarkFlagsMutuallyExclusive("list", "exam")
	return cmd
}

// examKey marks the commands of the exams.
const examKey = "exam"

// mockTasks is how many tasks a mock exam has, if the user does not say it.
const mockTasks = 10

// pickTasks shows the list again after each task, until the user closes it.
// With back, there is another screen behind the list.
func pickTasks(cmd *cobra.Command, exam string, back bool) error {
	for {
		l, err := newLab()
		if err != nil {
			return err
		}
		some, err := task.Of(l.Tasks, exam)
		if err != nil {
			return err
		}
		st, err := l.Store.Load()
		if err != nil {
			return err
		}
		t, err := tui.Pick(cmd.Context(), some, st, back)
		if err != nil || t == nil {
			return err
		}
		if !st.Exam.Running() && st.Task != nil && st.Task.ID == t.ID && st.Task.FinishedAt == nil {
			err = showView(cmd, l, true)
		} else {
			err = startTask(cmd, t.ID, startOptions{exam: exam, back: true})
		}
		// Without a yes to replace the work, the list opens again.
		if err != nil && !errors.Is(err, errFailed) {
			return err
		}
	}
}

// printList prints the tasks of one exam, or of all when it is empty.
func printList(exam string) error {
	l, err := newLab()
	if err != nil {
		return err
	}
	all := l.Tasks
	if exam != "" {
		if all, err = task.Of(all, exam); err != nil {
			return err
		}
	}
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	printStyled(tui.List(all, st.Best))
	return nil
}

func listCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list [exam]", Short: "List the tasks, of every exam or of one", Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return printList(strings.ToLower(strings.Join(args, "")))
		},
	}
}

func startCmd() *cobra.Command {
	var o startOptions
	cmd := &cobra.Command{
		Use: "start <task>", Short: "Prepare a task on a clean lab and show it", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return startTask(cmd, args[0], o)
		},
	}
	cmd.Flags().BoolVar(&o.plain, "no-tui", false, "print the task and exit")
	yesFlag(cmd, &o.yes)
	return cmd
}

// startOptions says how to start a task.
type startOptions struct {
	// exam is the one to take the task from. When it is empty, the task has its own.
	exam string
	// plain prints the task in place of opening the view, and yes asks nothing.
	plain, yes bool
	// back is true when there is another screen behind the view.
	back bool
	// before runs after the questions, and before the work.
	before func()
}

func startTask(cmd *cobra.Command, id string, o startOptions) error {
	var l *lab.Lab
	var t *task.Task
	// The lock ends before the view opens, so "check" can run next to it.
	err := withLab(func(ctx context.Context, lb *lab.Lab, _ []string) error {
		l = lb
		var err error
		if t, err = l.TaskOf(id, o.exam); err != nil {
			return err
		}
		if err := confirmReplace(l, o.yes); err != nil {
			return err
		}
		if o.before != nil {
			o.before()
		}
		return live(ctx, l, "Starting "+t.ID, false, func(ctx context.Context) error {
			return l.Start(ctx, t)
		})
	})(cmd, nil)
	if err != nil {
		return err
	}
	if !o.plain && interactive() {
		return showView(cmd, l, o.back)
	}
	fmt.Println()
	printStyled(tui.Statement(t, style(), width()))
	return nil
}

func viewCmd() *cobra.Command {
	return &cobra.Command{
		Use: "view", Short: "Show the current task again", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			l, err := newLab()
			if err != nil {
				return err
			}
			st, err := l.Store.Load()
			if err != nil {
				return err
			}
			if interactive() {
				if st.Exam.Running() {
					return runExam(cmd)
				}
				return showView(cmd, l, false)
			}
			if st.Exam.Running() {
				return lab.ErrExam
			}
			if st.Task == nil {
				return errors.New("no task in progress: run \"seatrials start <task>\"")
			}
			t, err := l.Current(st.Task)
			if err != nil {
				return err
			}
			printStyled(tui.Statement(t, style(), width()))
			return nil
		},
	}
}

func checkCmd() *cobra.Command {
	return &cobra.Command{
		Use: "check", Short: "Check the current task and show the score", Args: cobra.NoArgs,
		Long: "Check the current task and show the score.\nThe exit code is 0 only when every check passes.",
		RunE: withLab(func(ctx context.Context, l *lab.Lab, _ []string) error {
			var t *task.Task
			var attempt *state.Attempt
			err := live(ctx, l, "Checking", true, func(ctx context.Context) error {
				var err error
				if t, attempt, err = l.Check(ctx, true); err != nil {
					return err
				}
				return l.SyncKubeconfig(ctx)
			})
			if err != nil {
				return err
			}
			printStyled(tui.Report(t, attempt, width(), time.Now()))
			if got, total := state.Score(attempt.Results); got < total {
				return errFailed
			}
			return nil
		}),
	}
}

func solutionCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "solution [task]", Short: "Explain how to solve a task", Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			l, err := newLab()
			if err != nil {
				return err
			}
			st, err := l.Store.Load()
			if err != nil {
				return err
			}
			if st.Exam.Running() {
				return lab.ErrExam
			}
			id := ""
			switch {
			case len(args) == 1:
				id = args[0]
			case st.Task != nil:
				id = st.Task.ID
			default:
				return errors.New("no task in progress: run \"seatrials solution <task>\"")
			}
			t, err := l.Task(id)
			if err != nil {
				return err
			}
			if st.Task != nil && st.Task.ID == id && st.Task.FinishedAt == nil && !yes {
				if err := confirm("You have not finished this task. Show the solution?"); err != nil {
					return err
				}
			}
			printStyled(tui.Markdown(t.Explanation, style(), width()))
			return nil
		},
	}
	yesFlag(cmd, &yes)
	return cmd
}

func sshCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "ssh <node> [command...]", Short: "Open a shell in a node: " + strings.Join(lab.Nodes, ", "),
		Args: cobra.MinimumNArgs(1), DisableFlagsInUseLine: true,
		ValidArgsFunction: func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
			l, err := newLab()
			if err != nil || len(args) > 0 {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
			names, _ := l.Reachable()
			return names, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(_ *cobra.Command, args []string) error {
			l, err := newLab()
			if err != nil {
				return err
			}
			names, err := l.Reachable()
			if err != nil {
				return err
			}
			for _, n := range names {
				if n == args[0] {
					return l.Lima.Shell(n, args[1:])
				}
			}
			return fmt.Errorf("there is no node %q: use %s", args[0], strings.Join(names, " or "))
		},
	}
	// Flags after the node belong to the command that runs there.
	cmd.Flags().SetInterspersed(false)
	return cmd
}

func envCmd() *cobra.Command {
	return &cobra.Command{
		Use: "env", Short: "Print the setting that points kubectl to the lab", Args: cobra.NoArgs,
		Long: "Print the setting that points kubectl to the lab. Use it in a shell like this:\n\n  eval \"$(seatrials env)\"",
		RunE: func(*cobra.Command, []string) error {
			l, err := newLab()
			if err != nil {
				return err
			}
			fmt.Printf("export KUBECONFIG='%s'\n", strings.ReplaceAll(l.Kubeconfig(), "'", `'\''`))
			return nil
		},
	}
}

func upCmd() *cobra.Command {
	var empty, yes bool
	cmd := &cobra.Command{
		Use: "up", Short: "Start the lab with a working cluster", Args: cobra.NoArgs,
		Long: "Start the lab. If it is stopped in the middle of a task, the task continues.",
		RunE: withLab(func(ctx context.Context, l *lab.Lab, _ []string) error {
			st, err := l.Store.Load()
			if err != nil {
				return err
			}
			kind := task.LabCluster
			if empty {
				kind = task.LabEmpty
			} else if st.Task != nil {
				kind = st.Lab
			}
			// Without its VMs, the lab starts again from nothing.
			whole, err := l.Whole(ctx)
			if err != nil {
				return err
			}
			if st.Lab != kind || !whole {
				if err := confirmReplace(l, yes); err != nil {
					return err
				}
			}
			err = live(ctx, l, "Starting the lab", false, func(ctx context.Context) error {
				return l.Up(ctx, kind)
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "The lab is running: %s\n", strings.Join(lab.Nodes, ", "))
			return nil
		}),
	}
	cmd.Flags().BoolVar(&empty, "empty", false, "two clean VMs, without Kubernetes")
	yesFlag(cmd, &yes)
	return cmd
}

func resetCmd() *cobra.Command {
	var yes, results bool
	cmd := &cobra.Command{
		Use: "reset", Short: "Replace the lab with a clean one, or delete your results with --progress",
		Long: "Replace the lab with a clean one and leave the current task. Your best results stay.\n\n" +
			"With --progress, delete your best results instead, of every task or only of one. The lab stays as it is.",
		Example: "  seatrials reset\n  seatrials reset --progress\n  seatrials reset --progress node-not-ready",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 && !results {
				return errors.New("a task needs --progress: \"seatrials reset --progress <task>\"")
			}
			if len(args) > 1 {
				return errors.New("give only one task")
			}
			return nil
		},
	}
	cleanLab := withLab(func(ctx context.Context, l *lab.Lab, _ []string) error {
		if err := confirmReplace(l, yes); err != nil {
			return err
		}
		st, err := l.Store.Load()
		if err != nil {
			return err
		}
		kind := st.Lab
		if kind == "" {
			kind = task.LabCluster
		}
		err = live(ctx, l, "Cleaning the lab", false, func(ctx context.Context) error {
			return l.Fresh(ctx, kind)
		})
		_ = finished(err, "The lab is clean.")
		if err == nil && len(st.Best) > 0 {
			fmt.Fprintln(os.Stderr, "Your best results stay. To delete them: seatrials reset --progress")
		}
		return err
	})
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if results {
			return resetProgress(args, yes)
		}
		return cleanLab(cmd, args)
	}
	cmd.Flags().BoolVar(&results, "progress", false, "delete your best results, and keep the lab")
	yesFlag(cmd, &yes)
	return cmd
}

// resetProgress deletes the best results, of every task or only of one. It
// needs no VMs, so it does not need Lima either.
func resetProgress(args []string, yes bool) error {
	l, err := newLab()
	if err != nil {
		return err
	}
	unlock, err := l.Store.Lock()
	if err != nil {
		return err
	}
	defer unlock()
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	question := fmt.Sprintf("Delete all your best results (%d)? You can not get them back.", len(st.Best))
	if len(args) == 1 {
		// A result can be from a task that this version no longer has.
		if _, ok := st.Best[args[0]]; !ok {
			if _, err := l.Task(args[0]); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "There is no result for %q.\n", args[0])
			return nil
		}
		question = fmt.Sprintf("Delete your best result of %q? You can not get it back.", args[0])
	} else if len(st.Best) == 0 {
		fmt.Fprintln(os.Stderr, "There are no results to delete.")
		return nil
	}
	if !yes {
		if err := confirm(question); err != nil {
			return err
		}
	}
	if len(args) == 1 {
		delete(st.Best, args[0])
	} else {
		st.Best = nil
		if !st.Exam.Running() {
			st.Exam = nil
		}
	}
	if err := l.Store.Save(st); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Deleted. The lab stays as it is.")
	return nil
}

func downCmd() *cobra.Command {
	return &cobra.Command{
		Use: "down", Short: "Stop the VMs and keep the work", Args: cobra.NoArgs,
		RunE: withLab(func(ctx context.Context, l *lab.Lab, _ []string) error {
			return finished(live(ctx, l, "Stopping the lab", false, l.Down), "The VMs are stopped, and your work is kept.")
		}),
	}
}

func leaveCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "leave", Short: "Leave your task or mock exam, and delete its VMs", Args: cobra.NoArgs,
		Long: "Leave your task or mock exam, and delete its VMs. A mock exam ends without a score.\n\n" +
			"Your best results and your open lab stay. The saved cluster stays too, so the next task starts fast.",
		RunE: func(cmd *cobra.Command, _ []string) error { return leave(cmd, yes) },
	}
	yesFlag(cmd, &yes)
	return cmd
}

// leave asks, and deletes the VMs of the tasks.
func leave(cmd *cobra.Command, yes bool) error {
	return withLab(func(ctx context.Context, l *lab.Lab, _ []string) error {
		st, err := l.Store.Load()
		if err != nil {
			return err
		}
		question := "Delete the machines of the lab?"
		switch {
		case st.Exam.Running():
			question = "This ends your mock exam without a score (" + examLeft(st) + "), and deletes its machines. Continue?"
		case st.Task != nil && st.Task.FinishedAt == nil:
			question = fmt.Sprintf("This deletes your work on %q, and its machines. Continue?", st.Task.ID)
		}
		if !yes {
			if err := confirm(question); err != nil {
				return err
			}
		}
		if err := live(ctx, l, "Leaving the lab", false, l.Leave); err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, "The machines are gone. Your best results stay.")
		return nil
	})(cmd, nil)
}

func deleteCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "delete", Short: "Delete every VM of this tool, also your open lab", Args: cobra.NoArgs,
		RunE: withLab(func(ctx context.Context, l *lab.Lab, _ []string) error {
			if !yes {
				if err := confirm("Delete the lab VMs, your open lab with its saves, and the saved cluster? The next start takes a few minutes."); err != nil {
					return err
				}
			}
			return finished(live(ctx, l, "Deleting the lab", false, l.Delete), "Every VM is deleted. Your best results stay.")
		}),
	}
	yesFlag(cmd, &yes)
	return cmd
}

func verifyCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "verify <task>", Args: cobra.ExactArgs(1), Hidden: true,
		Short: "Test a task: its checks must fail after the setup and pass after the solution",
		RunE: withLab(func(ctx context.Context, l *lab.Lab, args []string) error {
			t, err := l.Task(args[0])
			if err != nil {
				return err
			}
			if err := confirmReplace(l, yes); err != nil {
				return err
			}
			if err := l.Start(ctx, t); err != nil {
				return err
			}
			_, attempt, err := l.Check(ctx, false)
			if err != nil {
				return err
			}
			printStyled("Before the solution\n", tui.Results(attempt, width()))
			for _, r := range attempt.Results {
				if r.Passed {
					return fmt.Errorf("the check %q passes before the solution", r.Name)
				}
			}
			fmt.Fprintln(os.Stderr, "Running the solution")
			if err := l.Solve(ctx, t); err != nil {
				return err
			}
			// The cluster needs some time to reach the expected state.
			for deadline := time.Now().Add(3 * time.Minute); ; {
				if _, attempt, err = l.Check(ctx, false); err != nil {
					return err
				}
				got, total := state.Score(attempt.Results)
				if got == total || time.Now().After(deadline) {
					printStyled("After the solution\n", tui.Results(attempt, width()))
					if got < total {
						return errors.New("the solution does not pass every check")
					}
					return l.SyncKubeconfig(ctx)
				}
				time.Sleep(3 * time.Second)
			}
		}),
	}
	yesFlag(cmd, &yes)
	return cmd
}

// version is set by the release build.
var version string

func currentVersion() string {
	if version != "" {
		return version
	}
	// "go install module@v1.2.3" records the version.
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return "dev"
}

// release is the answer of the search for a newer release, once done is closed.
// It is nil when the user has the newest one.
type release struct {
	done  chan struct{}
	newer *tui.Release
}

type releaseKey struct{}

// newerRelease waits for the answer, for the menu to show it.
func newerRelease(ctx context.Context) *tui.Release {
	r, ok := ctx.Value(releaseKey{}).(*release)
	if !ok {
		return nil
	}
	select {
	case <-r.done:
		return r.newer
	case <-ctx.Done():
		return nil
	}
}

// newVersion looks for a newer release while a command runs, and returns the
// function that shows it at the end. It never holds a command back for long.
// Commands that other programs read, such as env, do not look for it.
func newVersion(ctx context.Context, root *cobra.Command) (show func()) {
	var found *release
	root.PersistentPreRun = func(cmd *cobra.Command, _ []string) {
		dir, err := folder()
		switch cmd.Name() {
		case root.Name(), "tutorial", "list", "start", "view", "check", "solution", "up", "open", "status", "version":
		default:
			if cmd.Annotations[examKey] == "" {
				return
			}
		}
		if err != nil || os.Getenv("SEATRIALS_NO_UPDATE_CHECK") != "" || !term.IsTerminal(os.Stderr.Fd()) {
			return
		}
		r := &release{done: make(chan struct{})}
		found = r
		cmd.SetContext(context.WithValue(cmd.Context(), releaseKey{}, r))
		go func() {
			defer close(r.done)
			c := update.Checker{File: filepath.Join(dir, "latest.json"), URL: update.Latest}
			v := c.Newer(ctx, currentVersion(), cmd.Name() == "version")
			if program, err := os.Executable(); v != "" && err == nil {
				r.newer = &tui.Release{Version: v, Command: update.Command(program)}
			}
		}()
	}
	return func() {
		if found == nil || ctx.Err() != nil {
			return
		}
		select {
		case <-found.done:
			if r := found.newer; r != nil {
				_, _ = lipgloss.Fprint(os.Stderr, tui.NewVersion(*r, currentVersion()))
			}
		case <-time.After(time.Second):
		}
	}
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use: "version", Args: cobra.NoArgs,
		Short: "Print the version, and say if there is a newer one",
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintln(cmd.OutOrStdout(), currentVersion())
		},
	}
}

func exportCmd() *cobra.Command {
	return &cobra.Command{
		Use: "export <exam>", Args: cobra.ExactArgs(1), Hidden: true,
		Short: "Print the tasks of an exam as JSON for the website",
		RunE: func(_ *cobra.Command, args []string) error {
			l, err := newLab()
			if err != nil {
				return err
			}
			some, err := task.Of(l.Tasks, args[0])
			if err != nil {
				return err
			}
			return export.Write(os.Stdout, some)
		},
	}
}

func yesFlag(cmd *cobra.Command, yes *bool) {
	cmd.Flags().BoolVarP(yes, "yes", "y", false, "do not ask for confirmation")
}

// confirmReplace asks before the work of an unfinished task is lost.
func confirmReplace(l *lab.Lab, yes bool) error {
	st, err := l.Store.Load()
	if err == nil && !yes && st.Exam.Running() {
		return confirm("This ends your mock exam without a score (" + examLeft(st) + "). Continue?")
	}
	if err != nil || yes || st.Task == nil || st.Task.FinishedAt != nil {
		return err
	}
	return confirm(fmt.Sprintf("This deletes your work on %q. Continue?", st.Task.ID))
}

func confirm(question string) error {
	if !term.IsTerminal(os.Stdin.Fd()) {
		return fmt.Errorf("%s Use --yes to confirm", question)
	}
	fmt.Fprintf(os.Stderr, "%s [y/N] ", question)
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return nil
	}
	return errFailed
}

// printStyled drops the colors when the output is not a terminal, and the
// spaces that the renderer leaves at the end of each line.
func printStyled(parts ...string) {
	lines := strings.Split(strings.Join(parts, ""), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	_, _ = lipgloss.Print(strings.Join(lines, "\n"))
}

func interactive() bool {
	return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
}

func style() string {
	switch {
	case !interactive():
		return "notty"
	case lipgloss.HasDarkBackground(os.Stdin, os.Stdout):
		return "dark"
	}
	return "light"
}

func width() int {
	if w, _, err := term.GetSize(os.Stdout.Fd()); err == nil && w > 0 {
		return w
	}
	return 80
}

// shellIn is the command that opens a shell in a node, or runs a command in it.
func shellIn(ctx context.Context, l *lab.Lab, node string, command ...string) (*exec.Cmd, error) {
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return nil, err
	}
	if statuses[node] != lab.Running {
		return nil, fmt.Errorf("%s does not run. Start the lab with: seatrials up", node)
	}
	return l.Lima.ShellCommand(node, command...), nil
}
