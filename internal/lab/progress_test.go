package lab

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user-cube/seatrials-lab/internal/lima"
	"github.com/user-cube/seatrials-lab/internal/progress"
	"github.com/user-cube/seatrials-lab/internal/state"
)

// planned keeps the steps that the screen gets.
type planned struct {
	quiet
	steps *[]progress.Step
}

func (p planned) Plan(steps []progress.Step) { *p.steps = steps }

// The ship of the next time has the containers that the cluster had this time.
func TestContainersOfTheLastTime(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\necho '@count 3 12' >&2\necho '@count 14 14' >&2\n"
	if err := os.WriteFile(filepath.Join(bin, "limactl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	var steps []progress.Step
	l := &Lab{Lima: lima.Client{Home: t.TempDir()}, Store: state.Store{Dir: t.TempDir()}, Progress: planned{steps: &steps}}
	for _, want := range []int{0, 14} {
		if err := l.plan(stepStart, stepWait); err != nil {
			t.Fatal(err)
		}
		if steps[0].Expected != 0 || steps[1].Expected != want {
			t.Errorf("%d and %d containers, want 0 and %d", steps[0].Expected, steps[1].Expected, want)
		}
		l.begin(stepStart.ID)
		if err := l.done(); err != nil {
			t.Fatal(err)
		}
		l.begin(stepWait.ID)
		if err := l.waitCluster(t.Context(), controlPlane); err != nil {
			t.Fatal(err)
		}
		if err := l.done(); err != nil {
			t.Fatal(err)
		}
	}
}
