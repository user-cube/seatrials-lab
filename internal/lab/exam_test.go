package lab

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/user-cube/seatrials-lab/internal/lima"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/tasks"
)

// A limactl that keeps the status of each VM in a file. The file "work" goes
// with a VM, and the checks pass when it says "right". With the file "broken",
// a VM does not start.
const fake = `#!/bin/sh
cd "$LIMA_HOME" || exit 1
case "$1" in
list) for f in */status; do [ -f "$f" ] && printf '{"name":"%s","status":"%s"}\n' "${f%/status}" "$(cat "$f")"; done; exit 0 ;;
stop) printf Stopped > "$2/status" ;;
start) [ ! -f broken ] && printf Running > "$3/status" ;;
rename) [ "$(cat "$3/status")" = Stopped ] && [ ! -d "$4" ] && mv "$3" "$4" ;;
delete) rm -r "$3" ;;
shell) grep -qE 'Waits until the containers|systemd-run' || [ "$(cat "$4/work")" = right ] ;;
esac
`

type examTest struct {
	*testing.T
	*Lab
}

func newExamTest(t *testing.T, oneWay bool) examTest {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "limactl"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	settle = 0
	all, err := task.Load(tasks.FS, Nodes)
	if err != nil {
		t.Fatal(err)
	}
	x := examTest{t, &Lab{Lima: lima.Client{Home: t.TempDir()}, Store: state.Store{Dir: t.TempDir()}, Tasks: all, Progress: quiet{}}}
	// The start of the second VM waits for the process of the shared network.
	network := filepath.Join(x.Lima.Home, "_networks", "user-v2")
	x.ok(os.MkdirAll(network, 0o755))
	x.ok(os.WriteFile(filepath.Join(network, "usernet_user-v2.pid"), nil, 0o644))
	e := NewExam(task.ForExam(all)[:3])
	e.OneWay = oneWay
	x.ok(x.BeginExam(t.Context(), e))
	return x
}

func (x examTest) ok(err error) {
	x.Helper()
	if err != nil {
		x.Fatal(err)
	}
}

func (x examTest) state() *state.State {
	x.Helper()
	st, err := x.Store.Load()
	x.ok(err)
	return st
}

// work writes the file that goes with the VMs of the current task.
func (x examTest) work(text string) {
	x.Helper()
	for _, n := range Nodes {
		x.ok(os.WriteFile(filepath.Join(x.Lima.Home, n, "work"), []byte(text), 0o644))
	}
}

// clean stands for a clean lab with the next task, which needs real VMs.
func (x examTest) clean() {
	x.Helper()
	for _, n := range Nodes {
		x.ok(os.RemoveAll(filepath.Join(x.Lima.Home, n)))
		x.ok(os.MkdirAll(filepath.Join(x.Lima.Home, n), 0o755))
		x.ok(os.WriteFile(filepath.Join(x.Lima.Home, n, "status"), []byte("Running"), 0o644))
	}
	x.work("nothing")
	st := x.state()
	st.Lab, st.Task = task.LabCluster, &state.Attempt{ID: st.Exam.Tasks[st.Exam.At].ID}
	x.ok(x.Store.Save(st))
}

// read is the user who presses Enter and works for a minute.
func (x examTest) read() {
	x.Helper()
	st := x.state()
	st.Exam.Waiting, st.Exam.Tasks[st.Exam.At].Started = false, true
	st.Task.StartedAt = time.Now().Add(-time.Minute)
	x.ok(x.Store.Save(st))
}

func (x examTest) vms(want ...string) {
	x.Helper()
	statuses, err := x.Lima.Statuses(x.Context())
	x.ok(err)
	var got []string
	for n, s := range statuses {
		got = append(got, n+" "+s)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		x.Errorf("the VMs are %q, want %q", got, want)
	}
}

func TestExamGoesBackToATask(t *testing.T) {
	x := newExamTest(t, false)
	x.clean()
	x.read()
	if _, _, err := x.Check(t.Context(), true); !errors.Is(err, ErrExam) {
		t.Errorf("a check in the exam gives %v", err)
	}
	x.work("half of the first task")
	x.ok(x.GoTo(1))
	if e := x.state().Exam; !e.Waiting || e.Tasks[0].Seconds < 59 || e.Tasks[0].Seconds > 62 {
		t.Errorf("the clock did not stop after a minute: %+v", e)
	}
	x.ok(x.LeaveTask(t.Context()))
	x.vms("exam-1-lab-cp Stopped", "exam-1-lab-w1 Stopped")

	// The second task is right when the user leaves it.
	x.clean()
	x.read()
	x.work("right")
	x.ok(x.GoTo(0))
	x.ok(x.LeaveTask(t.Context()))
	if e := x.state().Exam; !e.Tasks[1].Done || e.Tasks[0].Done {
		t.Errorf("only the second task has its points: %+v", e.Tasks)
	}

	// The start fails once, and works the next time.
	broken := filepath.Join(x.Lima.Home, "broken")
	x.ok(os.WriteFile(broken, nil, 0o644))
	if x.OpenTask(t.Context()) == nil {
		t.Error("a VM that does not start gives no error")
	}
	if st := x.state(); !st.Exam.Tasks[0].Kept || st.Exam.Place(st.Task) != 0 {
		t.Error("the exam does not know that it has to try again")
	}
	x.ok(os.Remove(broken))
	x.ok(x.OpenTask(t.Context()))
	x.vms("exam-2-lab-cp Stopped", "exam-2-lab-w1 Stopped", "lab-cp Running", "lab-w1 Running")
	if text, _ := os.ReadFile(filepath.Join(x.Lima.Home, "lab-cp", "work")); string(text) != "half of the first task" {
		t.Errorf("the work is %q", text)
	}
	if e := x.state().Exam; e.Tasks[0].Kept || !e.Waiting {
		t.Errorf("got %+v", e)
	}

	// The end: the first task is wrong, and the third was never open.
	x.read()
	x.ok(x.EndExam())
	if got := ToMark(x.state().Exam); got != 1 {
		t.Errorf("%d tasks need their points", got)
	}
	if len(x.state().Best) != 0 {
		t.Error("the list shows a result before the end")
	}
	for range 2 {
		x.ok(x.MarkTask(t.Context()))
	}
	st := x.state()
	if e := st.Exam; e.Running() || e.Tasks[0].Fraction() != 0 || e.Tasks[1].Fraction() != 1 || e.Tasks[2].Started ||
		e.Tasks[0].Seconds < 119 || e.Tasks[0].Seconds > 123 {
		t.Errorf("got %+v", e)
	}
	if len(st.Best) != 2 || !st.Best[st.Exam.Tasks[1].ID].Solved() || st.Task != nil {
		t.Errorf("got the task %v, best %v", st.Task, st.Best)
	}
	x.vms("lab-cp Running", "lab-w1 Running")
}

// Every task that is not right starts again at the end.
func TestExamMarksTheKeptTasks(t *testing.T) {
	x := newExamTest(t, false)
	for place := range 3 {
		x.ok(x.GoTo(place))
		if place > 0 {
			x.ok(x.LeaveTask(t.Context()))
		}
		x.clean()
		x.read()
	}
	x.ok(x.EndExam())
	// The first two reach their state only after the user left them.
	for _, n := range []string{"exam-1-lab-cp", "exam-1-lab-w1", "exam-2-lab-cp", "exam-2-lab-w1"} {
		x.ok(os.WriteFile(filepath.Join(x.Lima.Home, n, "work"), []byte("right"), 0o644))
	}
	for i := 0; x.state().Exam.Running(); i++ {
		if i > 4 {
			t.Fatal("the exam does not end")
		}
		x.ok(x.MarkTask(t.Context()))
	}
	if e := x.state().Exam; e.Tasks[0].Fraction() != 1 || e.Tasks[1].Fraction() != 1 || e.Tasks[2].Fraction() != 0 {
		t.Errorf("got %+v", e.Tasks)
	}
	x.vms("lab-cp Running", "lab-w1 Running")
}

func TestExamOneWay(t *testing.T) {
	x := newExamTest(t, true)
	x.clean()
	x.read()
	x.work("right")
	x.ok(x.GoTo(1))
	x.ok(x.LeaveTask(t.Context()))
	if st := x.state(); !st.Exam.Tasks[0].Done || st.Exam.Tasks[0].Fraction() != 1 || st.Task != nil {
		t.Errorf("got %+v", st.Exam)
	}
	x.vms("lab-cp Running", "lab-w1 Running")
	// The user ends the exam before the second task starts.
	x.clean()
	x.ok(x.EndExam())
	x.ok(x.MarkTask(t.Context()))
	if st := x.state(); st.Exam.Running() || st.Exam.Tasks[1].Started || len(st.Best) != 1 {
		t.Errorf("got %+v, best %v", st.Exam, st.Best)
	}
}

func TestLeaveExam(t *testing.T) {
	x := newExamTest(t, false)
	x.clean()
	x.read()
	x.ok(x.GoTo(1))
	x.ok(x.LeaveTask(t.Context()))
	x.ok(x.leaveExam(t.Context()))
	x.vms()
	if x.state().Exam != nil {
		t.Error("the exam is still there")
	}
	// The result of an exam that ended stays.
	st, now := x.state(), time.Now()
	st.Exam = &state.Exam{ID: "cka", FinishedAt: &now}
	x.ok(x.Store.Save(st))
	x.ok(x.leaveExam(t.Context()))
	if x.state().Exam == nil {
		t.Error("the result is gone")
	}
}

// Up to version 1.15, the VMs had the name of the CKA.
func TestANewLabReplacesTheVMsWithOldNames(t *testing.T) {
	x := newExamTest(t, false)
	x.ok(x.leaveExam(t.Context()))
	for _, n := range []string{"cka-cp", "cka-w1", "base-empty-cka-cp", "base-cluster-cka-w1", "base-empty-lab-cp", "lab-w1"} {
		x.ok(os.MkdirAll(filepath.Join(x.Lima.Home, n), 0o755))
		x.ok(os.WriteFile(filepath.Join(x.Lima.Home, n, "status"), []byte("Running"), 0o644))
	}
	if whole, err := x.Whole(t.Context()); whole || err != nil {
		t.Errorf("got %v, %v, want no lab: only one of its VMs is there", whole, err)
	}
	x.ok(x.Down(t.Context()))
	x.vms("base-cluster-cka-w1 Stopped", "base-empty-cka-cp Stopped", "base-empty-lab-cp Stopped", "cka-cp Stopped", "cka-w1 Stopped", "lab-w1 Stopped")
	x.ok(x.clear(t.Context()))
	x.vms("base-empty-lab-cp Stopped")
}

func TestLeaveTheLab(t *testing.T) {
	x := newExamTest(t, false)
	x.clean()
	x.read()
	x.ok(x.GoTo(1))
	x.ok(x.LeaveTask(t.Context()))
	x.clean()
	// The saved cluster and the open lab are not of the exam.
	for _, n := range []string{"base-cluster-lab-cp", openFirst} {
		x.ok(os.MkdirAll(filepath.Join(x.Lima.Home, n), 0o755))
		x.ok(os.WriteFile(filepath.Join(x.Lima.Home, n, "status"), []byte("Stopped"), 0o644))
	}
	st := x.state()
	st.Best, st.Open = map[string]state.Best{"a": {}}, &state.Open{Masters: 1, Ready: true}
	x.ok(x.Store.Save(st))
	x.ok(os.WriteFile(x.Kubeconfig(), nil, 0o600))

	x.ok(x.Leave(t.Context()))
	x.vms("base-cluster-lab-cp Stopped", openFirst+" Stopped")
	st = x.state()
	if st.Exam != nil || st.Task != nil || st.Lab != "" || st.Open == nil || len(st.Best) != 1 {
		t.Errorf("the state is %+v", st)
	}
	if _, err := os.Stat(x.Kubeconfig()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the kubeconfig of the lab stays: %v", err)
	}
	// Without a lab, there is nothing to do.
	x.ok(x.Leave(t.Context()))

	// The kubeconfig is the one of the open lab while that runs.
	x.ok(os.WriteFile(filepath.Join(x.Lima.Home, openFirst, "status"), []byte("Running"), 0o644))
	x.ok(os.WriteFile(x.Kubeconfig(), nil, 0o600))
	x.ok(x.Leave(t.Context()))
	if _, err := os.Stat(x.Kubeconfig()); err != nil {
		t.Errorf("the kubeconfig of the open lab is gone: %v", err)
	}
}
