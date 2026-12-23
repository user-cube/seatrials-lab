package lab

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/user-cube/seatrials-lab/internal/progress"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

// quiet hides the checks, so the user does not see how many passed.
type quiet struct{}

func (quiet) Plan([]progress.Step) {}
func (quiet) Begin(string)         {}
func (quiet) Detail(string)        {}
func (quiet) Count(int, int)       {}

// ErrExam refuses what a real exam does not have.
var ErrExam = errors.New("a mock exam is in progress: it shows no results and no solutions before its end")

// settle is how long a task that is handed in can take to reach its state: a
// repaired control plane needs about a minute. The clock of the exam does not
// run then.
var settle = 90 * time.Second

// keptName is the name of a VM of a task that the user can come back to.
func keptName(place int, node string) string {
	return fmt.Sprintf("%s%d-%s", keptPrefix, place+1, node)
}

const keptPrefix = "exam-"

// deleteKept deletes the VMs that an exam kept.
func (l *Lab) deleteKept(ctx context.Context) error {
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	var names []string
	for n := range statuses {
		if strings.HasPrefix(n, keptPrefix) {
			names = append(names, n)
		}
	}
	return l.deleteVMs(ctx, names)
}

// leaveExam forgets a mock exam that did not end, and deletes the VMs that it
// kept. The result of one that ended stays.
func (l *Lab) leaveExam(ctx context.Context) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if st.Exam.Running() {
		st.Exam = nil
		if err := l.Store.Save(st); err != nil {
			return err
		}
	}
	return l.deleteKept(ctx)
}

// NewExam makes a mock exam of these tasks. The time is the sum of their times,
// and each domain has its weight in the score, however many tasks it has.
func NewExam(tasks []*task.Task) *state.Exam {
	count := map[string]int{}
	for _, t := range tasks {
		count[t.Domain]++
	}
	e := &state.Exam{ID: tasks[0].Exam.ID, Pass: tasks[0].Exam.Pass}
	for _, t := range tasks {
		e.Minutes += t.Minutes
		e.Tasks = append(e.Tasks, state.ExamTask{ID: t.ID, Weight: float64(t.Exam.Domains[t.Domain]) / float64(count[t.Domain])})
	}
	return e
}

// BeginExam saves a new mock exam. It has no lab yet.
func (l *Lab) BeginExam(ctx context.Context, e *state.Exam) error {
	if err := l.leaveExam(ctx); err != nil {
		return err
	}
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	e.Waiting = true
	st.Exam, st.Task = e, nil
	return l.Store.Save(st)
}

// exam loads the state of an exam in progress.
func (l *Lab) exam() (*state.State, error) {
	st, err := l.Store.Load()
	if err == nil && !st.Exam.Running() {
		err = errors.New("there is no mock exam in progress")
	}
	return st, err
}

// GoTo stops the clock and chooses the task to go to. LeaveTask and OpenTask do
// the work.
func (l *Lab) GoTo(place int) error {
	st, err := l.exam()
	if err != nil {
		return err
	}
	if place != st.Exam.Place(st.Task) {
		st.Exam.Pause(st.Task, time.Now())
		st.Exam.At = place
	}
	return l.Store.Save(st)
}

// EndExam stops the clock for good. MarkTask gives the points after it.
func (l *Lab) EndExam() error {
	st, err := l.exam()
	if err != nil {
		return err
	}
	st.Exam.Pause(st.Task, time.Now())
	st.Exam.Waiting, st.Exam.Marking = true, true
	return l.Store.Save(st)
}

// LeaveTask makes place for the VMs of another task. It keeps the VMs of this
// one, or checks it now if the user can not come back.
//
// Each step can run again: when the user stops the tool in the middle, the exam
// continues from the same point.
func (l *Lab) LeaveTask(ctx context.Context) error {
	st, err := l.exam()
	if err != nil {
		return err
	}
	place := st.Exam.Place(st.Task)
	if place < 0 {
		return errors.New("the exam has no task to leave")
	}
	if st.Exam.OneWay {
		if st.Exam.Tasks[place].Started {
			return l.mark(ctx, place)
		}
		st.Task = nil
		return l.Store.Save(st)
	}
	if err := l.plan(stepKeep); err != nil {
		return err
	}
	l.begin(stepKeep.ID)
	t := &st.Exam.Tasks[place]
	if !t.Kept {
		// A task that is right now has its points, so its VMs do not have to
		// start again at the end.
		if t.Started {
			if results, ok := l.tryChecks(ctx); ok {
				t.Results, t.Done = results, true
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		t.Kept = true
		if err := l.Store.Save(st); err != nil {
			return err
		}
	}
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	err = each(Nodes, func(n string) error {
		if statuses[n] == "" {
			return nil
		}
		if statuses[n] == "Running" {
			if err := l.Lima.Stop(ctx, n); err != nil {
				return err
			}
		}
		return l.Lima.Rename(ctx, n, keptName(place, n))
	})
	if err != nil {
		return err
	}
	if err := l.done(); err != nil {
		return err
	}
	if st, err = l.exam(); err != nil {
		return err
	}
	st.Lab, st.Task = "", nil
	return l.Store.Save(st)
}

// tryChecks runs the checks of the current task once, and says if all pass.
func (l *Lab) tryChecks(ctx context.Context) ([]state.Result, bool) {
	defer func(p progress.Reporter) { l.Progress = p }(l.Progress)
	l.Progress = quiet{}
	_, attempt, err := l.check(ctx, false)
	if err != nil {
		return nil, false
	}
	got, total := state.Score(attempt.Results)
	return attempt.Results, got == total
}

// OpenTask makes the lab of the task that the user goes to: a clean one, or the
// one that the user left. The clock waits for the user.
func (l *Lab) OpenTask(ctx context.Context) error {
	st, err := l.exam()
	if err != nil {
		return err
	}
	place := st.Exam.At
	if st.Exam.Tasks[place].Kept {
		return l.bringBack(ctx, place)
	}
	t, err := l.TaskOf(st.Exam.Tasks[place].ID, st.Exam.ID)
	if err != nil {
		return err
	}
	return l.start(ctx, t)
}

// bringBack starts the VMs that a task had when the user left it.
func (l *Lab) bringBack(ctx context.Context, place int) error {
	st, err := l.exam()
	if err != nil {
		return err
	}
	kept := &st.Exam.Tasks[place]
	t, err := l.TaskOf(kept.ID, st.Exam.ID)
	if err != nil {
		return err
	}
	if err := l.plan(stepReturn, stepAgain); err != nil {
		return err
	}
	l.begin(stepReturn.ID)
	// First of all, the state says whose VMs these are.
	st.Lab, st.Task = t.Lab, &state.Attempt{ID: t.ID, Exam: t.Exam.ID, StartedAt: time.Now()}
	if err := l.Store.Save(st); err != nil {
		return err
	}
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	var stopped []string
	for _, n := range Nodes {
		switch {
		case statuses[keptName(place, n)] != "":
			if err := l.Lima.Rename(ctx, keptName(place, n), n); err != nil {
				return err
			}
		case statuses[n] == "":
			return fmt.Errorf("the VM %s of this task is gone", n)
		case statuses[n] == "Running":
			continue
		}
		stopped = append(stopped, n)
	}
	if err := l.startAgain(ctx, stopped, t.Lab); err != nil {
		return err
	}
	if err := l.done(); err != nil {
		return err
	}
	l.begin(stepAgain.ID)
	if t.Lab == task.LabCluster && len(stopped) > 0 {
		if _, err := l.output(ctx, controlPlane, returnScript, nil); err != nil {
			return err
		}
	}
	if err := l.done(); err != nil {
		return err
	}
	if st, err = l.exam(); err != nil {
		return err
	}
	// The user can change the work again, so an earlier check does not count.
	// After the end of the exam, only a task without final results comes here.
	kept = &st.Exam.Tasks[place]
	kept.Kept, kept.Done, kept.Results = false, false, nil
	if err := l.Store.Save(st); err != nil {
		return err
	}
	return l.syncIfAnswers(ctx)
}

// syncIfAnswers updates the kubeconfig of the host. A task can have broken the
// node, so an error does not matter.
func (l *Lab) syncIfAnswers(ctx context.Context) error {
	_ = l.SyncKubeconfig(ctx)
	return ctx.Err()
}

// ToMark counts the tasks that still need their points after the end.
func ToMark(e *state.Exam) int {
	n := 0
	for _, t := range e.Tasks {
		if t.Started && !t.Done {
			n++
		}
	}
	return n
}

// MarkTask gives the points to one task after the end of the exam. When every
// task has them, it closes the exam and deletes the VMs that it kept.
func (l *Lab) MarkTask(ctx context.Context) error {
	st, err := l.exam()
	if err != nil {
		return err
	}
	// The task whose VMs run comes first.
	if place := st.Exam.Place(st.Task); place >= 0 && st.Exam.Tasks[place].Started && !st.Exam.Tasks[place].Done {
		// After a stop of the tool or of the computer, its VMs may not run.
		if err := l.bringBack(ctx, place); err != nil {
			return err
		}
		return l.mark(ctx, place)
	}
	for place, t := range st.Exam.Tasks {
		if t.Started && !t.Done {
			// The VMs of the task before are not needed any more.
			if err := l.deleteVMs(ctx, Nodes); err != nil {
				return err
			}
			if err := l.bringBack(ctx, place); err != nil {
				return err
			}
			return l.mark(ctx, place)
		}
	}
	if err := l.deleteKept(ctx); err != nil {
		return err
	}
	now := time.Now()
	e := st.Exam
	e.FinishedAt, e.Waiting, e.Marking = &now, false, false
	// Only now, because the list of tasks shows the best results.
	for i := range e.Tasks {
		t := &e.Tasks[i]
		t.Kept = false
		if t.Started {
			st.Keep(&state.Attempt{ID: t.ID, Results: t.Results, FinishedAt: &now,
				StartedAt: now.Add(-time.Duration(t.Seconds * float64(time.Second)))})
		}
	}
	st.Lab, st.Task = "", nil
	return l.Store.Save(st)
}

// mark checks the current task until it is right or has had enough time, and
// keeps the points without showing them.
func (l *Lab) mark(ctx context.Context, place int) error {
	if err := l.plan(stepHandIn); err != nil {
		return err
	}
	l.begin(stepHandIn.ID)
	defer func(p progress.Reporter) { l.Progress = p }(l.Progress)
	l.Progress = quiet{}
	var attempt *state.Attempt
	for deadline := time.Now().Add(settle); ; {
		var err error
		if _, attempt, err = l.check(ctx, false); err != nil {
			return err
		}
		if got, total := state.Score(attempt.Results); got == total || time.Now().After(deadline) {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
	st, err := l.exam()
	if err != nil {
		return err
	}
	t := &st.Exam.Tasks[place]
	t.Results, t.Done = attempt.Results, true
	st.Task = nil
	return l.Store.Save(st)
}
