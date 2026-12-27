package cli

import (
	"testing"

	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/internal/tutorial"
)

func TestTheTutorialIsNoExamTask(t *testing.T) {
	t.Setenv("SEATRIALS_HOME", t.TempDir())
	l, err := newLab()
	if err != nil {
		t.Fatal(err)
	}
	if x, err := l.Task(tutorial.ID); err != nil || !tutorial.Is(x) {
		t.Errorf("got %v and %v, want the tutorial", x, err)
	}
	if task.Find(l.Tasks, tutorial.ID, "") != nil {
		t.Error("the tutorial is in the list of the tasks")
	}
}
