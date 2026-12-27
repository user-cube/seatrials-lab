package cli

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/tasks"
)

func TestSSHPassesFlagsToTheNode(t *testing.T) {
	cmd := sshCmd()
	want := []string{"lab-w1", "systemctl", "enable", "--now", "-q", "kubelet"}
	if err := cmd.ParseFlags(want); err != nil {
		t.Fatal(err)
	}
	if got := cmd.Flags().Args(); !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestResetProgress(t *testing.T) {
	store := state.Store{Dir: t.TempDir()}
	t.Setenv("SEATRIALS_HOME", store.Dir)
	err := store.Save(&state.State{
		Lab:  "cluster",
		Task: &state.Attempt{ID: "app-start", StartedAt: time.Now()},
		Best: map[string]state.Best{"node-not-ready": {Points: 8, Total: 8}, "app-start": {Points: 1, Total: 8}, "old-task": {Points: 1, Total: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) error {
		cmd := root()
		cmd.SetArgs(append([]string{"reset"}, args...))
		return cmd.Execute()
	}
	left := func(want int) {
		t.Helper()
		st, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		if len(st.Best) != want || st.Lab != "cluster" || st.Task == nil {
			t.Errorf("got %+v, want %d results, and the lab and the task as they were", st, want)
		}
	}
	for _, args := range [][]string{{"node-not-ready"}, {"--progress", "a", "b"}, {"--progress", "--yes", "no-such-task"}} {
		if run(args...) == nil {
			t.Errorf("%q works", args)
		}
	}
	left(3)
	for _, c := range []struct {
		task string
		left int
	}{{"node-not-ready", 2}, {"node-not-ready", 2}, {"old-task", 1}} {
		if err := run("--progress", "--yes", c.task); err != nil {
			t.Error(err)
		}
		left(c.left)
	}
	if err := run("--progress", "--yes"); err != nil {
		t.Error(err)
	}
	left(0)
}

func TestEveryExamHasACommand(t *testing.T) {
	t.Setenv("SEATRIALS_HOME", t.TempDir())
	exams, err := task.Exams(tasks.FS)
	if err != nil || len(exams) == 0 {
		t.Fatalf("got %d exams, %v", len(exams), err)
	}
	for _, e := range exams {
		// An exam with the name of another command would never open.
		cmd, _, err := root().Find([]string{e.ID})
		if err != nil || cmd.Annotations[examKey] != e.ID {
			t.Errorf("%q opens %q, %v", e.ID, cmd.Name(), err)
		}
		for _, args := range [][]string{{e.ID, "--list"}, {"list", e.ID}} {
			cmd := root()
			cmd.SetArgs(args)
			if err := cmd.Execute(); err != nil {
				t.Errorf("%q: %v", args, err)
			}
		}
	}
}

func TestBreakNeedsAnOpenLab(t *testing.T) {
	t.Setenv("SEATRIALS_HOME", t.TempDir())
	for _, args := range [][]string{{"--yes"}, {"--check"}, {"--hint"}, {"--solution", "--yes"}, {"--undo"}, {"--check", "--hint"}, {"extra"}} {
		cmd := root()
		cmd.SetArgs(append([]string{"break"}, args...))
		if cmd.Execute() == nil {
			t.Errorf("%q works", args)
		}
	}
}

func TestOpenRefusesWhatItCanNotDo(t *testing.T) {
	t.Setenv("SEATRIALS_HOME", t.TempDir())
	for _, args := range [][]string{{"--masters", "2"}, {"--workers", "11"}, {"--tools", "kcna"}, {"--tools", "cks", "--empty"}, {"--kubernetes", "1.20"}, {"--kubernetes", "1.36", "--empty"}, {"--save", "a", "--restore", "b"}, {"--saves", "--new"}, {"--save", ""}, {"--save", "Not Good"}, {"--restore", "nothing"}, {"--delete-save", "nothing"}, {"--delete", "--new"}, {"--delete", "--masters", "3"}, {"extra"}} {
		cmd := root()
		cmd.SetArgs(append([]string{"open"}, args...))
		if cmd.Execute() == nil {
			t.Errorf("%q works", args)
		}
	}
}

func TestResultsForTheWebsite(t *testing.T) {
	store := state.Store{Dir: t.TempDir()}
	t.Setenv("SEATRIALS_HOME", store.Dir)
	t.Chdir(t.TempDir())
	run := func(args ...string) error {
		cmd := root()
		cmd.SetArgs(append([]string{"results"}, args...))
		return cmd.Execute()
	}
	if run() == nil {
		t.Error("it saves a file without results")
	}
	if err := store.Save(&state.State{Best: map[string]state.Best{"app-start": {Points: 1, Total: 8, Seconds: 90}}}); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second time replaces the file
		if err := run(); err != nil {
			t.Fatal(err)
		}
	}
	text, err := os.ReadFile(resultsFile)
	if err != nil {
		t.Fatal(err)
	}
	var got results
	if err := json.Unmarshal(text, &got); err != nil || got.App != "seatrials-lab" || got.Version != 1 || got.Tasks["app-start"].Points != 1 {
		t.Errorf("got %s, %v", text, err)
	}
	if err := os.WriteFile("mine.json", []byte(`{"app":"mine"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if run("mine.json") == nil {
		t.Error("it writes over a file of the user")
	}
}

func TestHelpGroupsEveryCommand(t *testing.T) {
	t.Setenv("SEATRIALS_HOME", t.TempDir())
	for _, c := range root().Commands() {
		if c.GroupID == "" && !c.Hidden && c.Name() != "version" {
			t.Errorf("%q has no group in the help", c.Name())
		}
	}
	// The tests have no terminal, so the menu does not open.
	cmd := root()
	cmd.SetArgs(nil)
	var out strings.Builder
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil || !strings.Contains(out.String(), "Virtual machines:") {
		t.Errorf("got %v and %q, want the help", err, out.String())
	}
	cmd = root()
	cmd.SetArgs([]string{"no-such-command"})
	if cmd.Execute() == nil {
		t.Error("an unknown command works")
	}
}
