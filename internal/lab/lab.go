// Package lab builds the virtual machines and runs the tasks on them.
//
// Each kind of lab has two stopped base VMs. A lab is a clone of them, so a
// clean one takes seconds. The cluster base is made by running the solution of
// the kubeadm-install task on the empty base.
package lab

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/user-cube/seatrials-lab/internal/lima"
	"github.com/user-cube/seatrials-lab/internal/progress"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

// Versions used in the lab. The exam follows the minor version of the
// curriculum: https://github.com/cncf/curriculum
const (
	K8sMinor      = "1.37"
	CalicoVersion = "v3.33.1"
)

const (
	controlPlane = "lab-cp"
	apiServer    = "https://127.0.0.1:16443"
	contextName  = "seatrials"
	clusterTask  = "kubeadm-install"
	checkTimeout = 30 * time.Second
)

// Nodes are the names of the lab VMs.
var Nodes = []string{controlPlane, "lab-w1"}

var addresses = map[string]string{controlPlane: "10.110.0.11", "lab-w1": "10.110.0.12"}

// oldNodes are the names that the VMs had up to version 1.15. A new lab
// replaces the VMs that still have them.
var oldNodes = []string{"cka-cp", "cka-w1"}

//go:embed node.yaml
var nodeTemplate []byte

//go:embed wait.sh
var waitScript string

//go:embed return.sh
var returnScript string

//go:embed kubelet.sh
var kubeletScript string

// Lab controls the VMs in one folder.
type Lab struct {
	Lima  lima.Client
	Store state.Store
	Tasks []*task.Task
	// Tutorial is a task outside of the exams, and has no result.
	Tutorial *task.Task
	Progress progress.Reporter

	step      string
	stepStart time.Time
	// containers is how many of them the step waits for.
	containers int
}

// Kubeconfig is the path of the kubeconfig file for the host.
func (l *Lab) Kubeconfig() string { return filepath.Join(l.Store.Dir, "kubeconfig") }

// Task finds a task by its id.
func (l *Lab) Task(id string) (*task.Task, error) {
	return l.TaskOf(id, "")
}

// Current finds the task of an attempt, as the exam of the attempt has it.
func (l *Lab) Current(a *state.Attempt) (*task.Task, error) { return l.TaskOf(a.ID, a.Exam) }

// TaskOf finds a task by its id, as one exam has it.
func (l *Lab) TaskOf(id, exam string) (*task.Task, error) {
	if t := task.Find(l.Tasks, id, exam); t != nil {
		return t, nil
	}
	if l.Tutorial != nil && l.Tutorial.ID == id {
		return l.Tutorial, nil
	}
	return nil, fmt.Errorf("there is no task %q: run \"seatrials list\" to see them", id)
}

// The steps of the work, with the times measured on a Mac with Apple silicon.
var (
	stepRemove  = progress.Step{ID: "remove", Title: "Remove the old VMs", Estimate: 2 * time.Second}
	stepVMs     = progress.Step{ID: "vms", Title: "Create 2 Ubuntu VMs", Estimate: 55 * time.Second}
	stepInstall = progress.Step{ID: "install", Title: "Install Kubernetes " + K8sMinor, Estimate: 65 * time.Second}
	stepSettle  = progress.Step{ID: "settle", Title: "Wait for the new cluster", Estimate: 60 * time.Second, Containers: true}
	stepSave    = progress.Step{ID: "save", Title: "Save a copy for next time", Estimate: 10 * time.Second}
	stepClone   = progress.Step{ID: "clone", Title: "Clone clean VMs", Estimate: 12 * time.Second}
	stepStart   = progress.Step{ID: "start", Title: "Start the VMs", Estimate: 10 * time.Second}
	stepWait    = progress.Step{ID: "wait", Title: "Wait for the cluster", Estimate: 55 * time.Second, Containers: true}
	stepSetup   = progress.Step{ID: "setup", Title: "Prepare the task", Estimate: 60 * time.Second}
	stepStop    = progress.Step{ID: "stop", Title: "Stop the VMs", Estimate: 30 * time.Second}
	stepDelete  = progress.Step{ID: "delete", Title: "Delete every VM", Estimate: 3 * time.Second}
	stepCheck   = progress.Step{ID: "check", Title: "Check your work", Estimate: 2 * time.Second}
	stepKeep    = progress.Step{ID: "keep", Title: "Stop its VMs and keep them", Estimate: 35 * time.Second}
	stepReturn  = progress.Step{ID: "return", Title: "Start its VMs again", Estimate: 10 * time.Second}
	stepAgain   = progress.Step{ID: "again", Title: "Wait for its cluster", Estimate: 45 * time.Second, Containers: true}
	stepHandIn  = progress.Step{ID: "handin", Title: "Check the task", Estimate: 10 * time.Second}
	stepSolve   = progress.Step{ID: "solve", Title: "Run the solution", Estimate: 60 * time.Second}
)

// plan announces the steps, with the times of this computer if they are known.
// The setup time depends on the task, so its key has the name of the task.
func (l *Lab) plan(steps ...progress.Step) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	for i, s := range steps {
		if seconds, ok := st.Seconds[s.ID]; ok {
			steps[i].Estimate = time.Duration(seconds * float64(time.Second))
		}
		steps[i].Expected = st.Containers[s.ID]
	}
	l.Progress.Plan(steps)
	return nil
}

func (l *Lab) begin(id string) {
	l.step, l.stepStart, l.containers = id, time.Now(), 0
	l.Progress.Begin(id)
}

// done saves how long the current step took.
func (l *Lab) done() error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if st.Seconds == nil {
		st.Seconds = map[string]float64{}
	}
	st.Seconds[l.step] = time.Since(l.stepStart).Round(100 * time.Millisecond).Seconds()
	if l.containers > 0 {
		if st.Containers == nil {
			st.Containers = map[string]int{}
		}
		st.Containers[l.step] = l.containers
	}
	return l.Store.Save(st)
}

// freshSteps lists what a clean lab needs, which depends on what is saved.
func (l *Lab) freshSteps(ctx context.Context, kind string) ([]progress.Step, error) {
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return nil, err
	}
	var steps []progress.Step
	if len(replaced(statuses)) > 0 {
		steps = append(steps, stepRemove)
	}
	saved, err := l.baseReady(ctx, kind)
	if err != nil {
		return nil, err
	}
	if !saved {
		empty, err := l.baseReady(ctx, task.LabEmpty)
		if err != nil {
			return nil, err
		}
		if !empty {
			steps = append(steps, stepVMs)
		}
		if kind == task.LabCluster {
			steps = append(steps, stepInstall, stepSettle, stepSave)
		}
	}
	steps = append(steps, stepClone)
	if kind == task.LabCluster {
		steps = append(steps, stepWait)
	}
	return steps, nil
}

// each runs f for every item at the same time and joins the errors.
func each[T any](items []T, f func(T) error) error {
	errs := make([]error, len(items))
	var wg sync.WaitGroup
	for i, item := range items {
		wg.Go(func() { errs[i] = f(item) })
	}
	wg.Wait()
	return errors.Join(errs...)
}

func baseName(kind, node string) string { return "base-" + kind + "-" + node }

// Up makes sure that a lab is running. It keeps the current VMs if they
// already hold this kind of lab.
func (l *Lab) Up(ctx context.Context, kind string) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	keep := st.Lab == kind
	for _, n := range Nodes {
		keep = keep && statuses[n] != ""
	}
	if !keep {
		return l.Fresh(ctx, kind)
	}
	steps, stop, err := l.pause(ctx, true)
	if err != nil {
		return err
	}
	if err := l.plan(append(steps, stepStart)...); err != nil {
		return err
	}
	if err := stop(); err != nil {
		return err
	}
	l.begin(stepStart.ID)
	var stopped []string
	for _, n := range Nodes {
		if statuses[n] != "Running" {
			stopped = append(stopped, n)
		}
	}
	if err := l.startAgain(ctx, stopped, kind); err != nil {
		return err
	}
	if err := l.done(); err != nil {
		return err
	}
	return l.SyncKubeconfig(ctx)
}

// startAgain starts VMs that hold the work of the user.
func (l *Lab) startAgain(ctx context.Context, stopped []string, kind string) error {
	if err := l.Lima.StartAll(ctx, stopped); err != nil || kind != task.LabCluster || !slices.Contains(stopped, controlPlane) {
		return err
	}
	_, err := l.output(ctx, controlPlane, kubeletScript, nil)
	return err
}

// Fresh replaces the lab with a clean one and forgets the current task.
func (l *Lab) Fresh(ctx context.Context, kind string) error {
	if err := l.leaveExam(ctx); err != nil {
		return err
	}
	return l.fresh(ctx, kind)
}

// fresh makes the clean lab. The extra steps are part of the plan, and the
// caller runs them after it.
func (l *Lab) fresh(ctx context.Context, kind string, extra ...progress.Step) error {
	steps, err := l.freshSteps(ctx, kind)
	if err != nil {
		return err
	}
	pause, stop, err := l.pause(ctx, true)
	if err != nil {
		return err
	}
	if err := l.plan(slices.Concat(pause, steps, extra)...); err != nil {
		return err
	}
	if err := stop(); err != nil {
		return err
	}
	if steps[0].ID == stepRemove.ID {
		l.begin(stepRemove.ID)
	}
	if err := l.clear(ctx); err != nil {
		return err
	}
	if err := l.ensureBase(ctx, kind); err != nil {
		return err
	}
	l.begin(stepClone.ID)
	if err := l.boot(ctx, kind); err != nil {
		return err
	}
	if err := l.done(); err != nil {
		return err
	}
	if kind == task.LabCluster {
		l.begin(stepWait.ID)
		if err := l.waitCluster(ctx, controlPlane); err != nil {
			return err
		}
		if err := l.done(); err != nil {
			return err
		}
	}
	if err := l.setLab(kind); err != nil {
		return err
	}
	return l.SyncKubeconfig(ctx)
}

// replaced are the VMs that a new lab takes the place of: the ones of the
// current lab, and every one with an old name.
func replaced(statuses map[string]string) []string {
	var names []string
	for n := range statuses {
		if slices.Contains(Nodes, n) || slices.ContainsFunc(oldNodes, func(old string) bool { return strings.HasSuffix(n, old) }) {
			names = append(names, n)
		}
	}
	return names
}

// Whole is true when the VMs of the lab exist, running or not.
func (l *Lab) Whole(ctx context.Context) (bool, error) {
	statuses, err := l.Lima.Statuses(ctx)
	for _, n := range Nodes {
		if statuses[n] == "" {
			return false, err
		}
	}
	return true, err
}

// clear deletes the lab VMs. The base VMs stay.
func (l *Lab) clear(ctx context.Context) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	st.Lab, st.Task = "", nil
	if err := l.Store.Save(st); err != nil {
		return err
	}
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	return l.deleteVMs(ctx, replaced(statuses))
}

func (l *Lab) setLab(kind string) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	st.Lab = kind
	return l.Store.Save(st)
}

func (l *Lab) deleteVMs(ctx context.Context, names []string) error {
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	return each(names, func(n string) error {
		if statuses[n] == "" {
			return nil
		}
		return l.Lima.Delete(ctx, n)
	})
}

func (l *Lab) boot(ctx context.Context, kind string) error {
	err := each(Nodes, func(n string) error { return l.Lima.Clone(ctx, baseName(kind, n), n) })
	if err != nil {
		return err
	}
	return l.Lima.StartAll(ctx, Nodes)
}

func (l *Lab) waitCluster(ctx context.Context, node string) error {
	_, err := l.output(ctx, node, waitScript, func(line string) {
		var ready, total int
		if n, _ := fmt.Sscanf(line, "@count %d %d", &ready, &total); n == 2 && total > 0 {
			l.containers = total
			l.Progress.Count(ready, total)
			l.Progress.Detail(fmt.Sprintf("%d of %d containers ready", ready, total))
		}
	})
	return err
}

// output runs a script and puts the end of its log in the error. The function
// line gets the log while the script runs, and it can be nil.
func (l *Lab) output(ctx context.Context, node, body string, line func(string), env ...string) (string, error) {
	log := &lineWriter{line: line}
	// The last value wins, so a caller can choose another version.
	env = append([]string{"K8S_MINOR=" + K8sMinor, "CALICO_VERSION=" + CalicoVersion}, env...)
	if node == controlPlane || node == openFirst {
		env = append(env, "KUBECONFIG=/etc/kubernetes/admin.conf")
	}
	out, err := l.Lima.Script(ctx, node, body, env, log)
	if err != nil && ctx.Err() == nil {
		err = fmt.Errorf("script on %s: %w\n%s", node, err, lima.Tail(log.all.String()+out, 15))
	}
	return out, err
}

// lineWriter keeps everything, and gives each full line to a function.
type lineWriter struct {
	all  bytes.Buffer
	rest []byte
	line func(string)
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.all.Write(p)
	if w.line == nil {
		return len(p), nil
	}
	w.rest = append(w.rest, p...)
	for {
		i := bytes.IndexByte(w.rest, '\n')
		if i < 0 {
			return len(p), nil
		}
		if text := strings.TrimSpace(string(w.rest[:i])); text != "" {
			w.line(text)
		}
		w.rest = w.rest[i+1:]
	}
}

// runSteps runs the steps in order. Each step gets the last line that the one
// before it printed, in $PREVIOUS. The function detail gets the name of each
// script as it begins, and it can be nil.
func (l *Lab) runSteps(ctx context.Context, steps []task.Step, detail func(string)) error {
	previous := ""
	for i, s := range steps {
		if detail != nil {
			l.Progress.Count(i, len(steps))
			detail(s.Script + " on " + strings.Join(s.Nodes, " and "))
		}
		outputs := make([]string, len(s.Nodes))
		index := map[string]int{}
		for i, n := range s.Nodes {
			index[n] = i
		}
		err := each(s.Nodes, func(n string) error {
			out, err := l.output(ctx, n, s.Body, nil, "PREVIOUS="+previous)
			outputs[index[n]] = out
			return err
		})
		if err != nil {
			return fmt.Errorf("%s: %w", s.Script, err)
		}
		previous = lima.Tail(outputs[len(outputs)-1], 1)
	}
	return nil
}

// fingerprint changes when the sources of a base change.
func (l *Lab) fingerprint(kind string) (string, error) {
	h := sha256.New()
	h.Write(nodeTemplate)
	if kind != task.LabEmpty {
		t, err := l.Task(clusterTask)
		if err != nil {
			return "", err
		}
		version := K8sMinor
		node, isNode := strings.CutPrefix(kind, nodeBase)
		if isNode && node != "" {
			version = strings.TrimPrefix(node, "-")
		}
		fmt.Fprint(h, version, CalicoVersion, t.Solution)
		if isNode {
			fmt.Fprint(h, openImagesScript)
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))[:16], nil
}

// baseReady is true when the saved VMs exist and match the current sources.
func (l *Lab) baseReady(ctx context.Context, kind string) (bool, error) {
	st, err := l.Store.Load()
	if err != nil {
		return false, err
	}
	want, err := l.fingerprint(kind)
	if err != nil {
		return false, err
	}
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return false, err
	}
	ready := st.Bases[kind] == want
	for _, n := range Nodes {
		ready = ready && statuses[baseName(kind, n)] == "Stopped"
	}
	return ready, nil
}

func (l *Lab) ensureBase(ctx context.Context, kind string) error {
	ready, err := l.baseReady(ctx, kind)
	if err != nil || ready {
		return err
	}
	want, err := l.fingerprint(kind)
	if err != nil {
		return err
	}
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	var names []string
	for _, n := range Nodes {
		names = append(names, baseName(kind, n))
	}
	delete(st.Bases, kind)
	if err := l.Store.Save(st); err != nil {
		return err
	}
	if err := l.deleteVMs(ctx, names); err != nil {
		return err
	}
	if kind == task.LabCluster {
		err = l.buildCluster(ctx)
	} else {
		err = l.buildEmpty(ctx)
	}
	if err != nil {
		return err
	}
	if st, err = l.Store.Load(); err != nil {
		return err
	}
	st.Bases[kind] = want
	return l.Store.Save(st)
}

func (l *Lab) buildEmpty(ctx context.Context) error {
	l.begin(stepVMs.ID)
	template, err := os.CreateTemp("", "seatrials-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(template.Name())
	if _, err := template.Write(nodeTemplate); err != nil {
		return err
	}
	if err := template.Close(); err != nil {
		return err
	}
	create := func(n string) error {
		name := baseName(task.LabEmpty, n)
		params := map[string]string{"node": n, "ip": addresses[n]}
		if err := l.Lima.Create(ctx, name, template.Name(), params); err != nil {
			return err
		}
		if err := l.Lima.Start(ctx, name); err != nil {
			return err
		}
		return l.Lima.Stop(ctx, name)
	}
	// The first VM downloads the image, so the second one finds it in the cache.
	for i, n := range Nodes {
		l.Progress.Count(i, len(Nodes))
		l.Progress.Detail(n)
		if err := create(n); err != nil {
			return err
		}
	}
	return l.done()
}

// buildCluster makes the cluster in the lab VMs, and then keeps a copy of them.
func (l *Lab) buildCluster(ctx context.Context) error {
	if err := l.ensureBase(ctx, task.LabEmpty); err != nil {
		return err
	}
	t, err := l.Task(clusterTask)
	if err != nil {
		return err
	}
	l.begin(stepInstall.ID)
	if err := l.boot(ctx, task.LabEmpty); err != nil {
		return err
	}
	if err := l.runSteps(ctx, t.Solution, l.Progress.Detail); err != nil {
		return err
	}
	if err := l.done(); err != nil {
		return err
	}
	l.begin(stepSettle.ID)
	if err := l.waitCluster(ctx, controlPlane); err != nil {
		return err
	}
	if err := l.done(); err != nil {
		return err
	}
	l.begin(stepSave.ID)
	err = each(Nodes, func(n string) error {
		if err := l.Lima.Stop(ctx, n); err != nil {
			return err
		}
		return l.Lima.Clone(ctx, n, baseName(task.LabCluster, n))
	})
	if err != nil {
		return err
	}
	if err := l.deleteVMs(ctx, Nodes); err != nil {
		return err
	}
	return l.done()
}

// Start prepares a clean lab with the problem of a task, and starts its clock.
// It leaves a mock exam that is in progress.
func (l *Lab) Start(ctx context.Context, t *task.Task) error {
	if err := l.leaveExam(ctx); err != nil {
		return err
	}
	return l.start(ctx, t)
}

func (l *Lab) start(ctx context.Context, t *task.Task) error {
	var extra []progress.Step
	setup := stepSetup
	setup.ID += "-" + t.ID
	if len(t.Setup) > 0 {
		extra = append(extra, setup)
	}
	if err := l.fresh(ctx, t.Lab, extra...); err != nil {
		return err
	}
	if len(t.Setup) > 0 {
		l.begin(setup.ID)
		// No details here: they would give the problem away.
		if err := l.runSteps(ctx, t.Setup, nil); err != nil {
			// The VMs now hold half a problem, so the next "up" must replace them.
			return errors.Join(err, l.setLab(""))
		}
		if err := l.done(); err != nil {
			return err
		}
	}
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	st.Task = &state.Attempt{ID: t.ID, Exam: t.Exam.ID, StartedAt: time.Now()}
	if st.Exam.Running() {
		st.Exam.Waiting = true
	}
	return l.Store.Save(st)
}

// Solve runs the reference solution of a task.
func (l *Lab) Solve(ctx context.Context, t *task.Task) error {
	if err := l.plan(stepSolve); err != nil {
		return err
	}
	l.begin(stepSolve.ID)
	return l.runSteps(ctx, t.Solution, l.Progress.Detail)
}

// Check runs the checks of the current task and saves the results. With keep,
// the result can become the best one of the task. A mock exam shows no results
// before its end.
func (l *Lab) Check(ctx context.Context, keep bool) (*task.Task, *state.Attempt, error) {
	st, err := l.Store.Load()
	if err != nil {
		return nil, nil, err
	}
	if st.Exam.Running() {
		return nil, nil, ErrExam
	}
	return l.check(ctx, keep)
}

func (l *Lab) check(ctx context.Context, keep bool) (*task.Task, *state.Attempt, error) {
	st, err := l.Store.Load()
	if err != nil {
		return nil, nil, err
	}
	if st.Task == nil {
		return nil, nil, errors.New("no task in progress: run \"seatrials start <task>\"")
	}
	t, err := l.Current(st.Task)
	if err != nil {
		return nil, nil, err
	}
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, n := range Nodes {
		if statuses[n] != "Running" {
			return nil, nil, fmt.Errorf("%s is not running: run \"seatrials up\"", n)
		}
	}

	if err := l.plan(stepCheck); err != nil {
		return nil, nil, err
	}
	l.begin(stepCheck.ID)
	now := time.Now()
	var finished atomic.Int32
	results := make([]state.Result, len(t.Checks))
	index := make([]int, len(t.Checks))
	for i := range index {
		index[i] = i
	}
	_ = each(index, func(i int) error {
		results[i] = l.runCheck(ctx, t.Checks[i])
		l.Progress.Count(int(finished.Add(1)), len(t.Checks))
		return nil
	})
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	st.Task.Record(results, now)
	switch {
	case !keep:
	case t == l.Tutorial:
		st.Tutorial = st.Tutorial || st.Task.FinishedAt != nil
	default:
		st.Keep(st.Task)
	}
	return t, st.Task, l.Store.Save(st)
}

func (l *Lab) runCheck(ctx context.Context, c task.Check) state.Result {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	r := state.Result{Name: c.Name, Points: c.Points}
	var log bytes.Buffer
	var env []string
	if c.Node == controlPlane {
		env = append(env, "KUBECONFIG=/etc/kubernetes/admin.conf")
	}
	out, err := l.Lima.Script(ctx, c.Node, c.Run, env, &log)
	if err == nil {
		r.Passed = true
		return r
	}
	r.Expected = c.Expected
	switch {
	case ctx.Err() != nil:
		r.Found = fmt.Sprintf("no answer in %s", checkTimeout)
	case strings.TrimSpace(out) != "":
		r.Found = lima.Tail(out, 1)
	default:
		r.Found = lima.Tail(log.String(), 1)
	}
	return r
}

// Down stops the VMs and keeps their disks.
func (l *Lab) Down(ctx context.Context) error {
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	if err := l.plan(stepStop); err != nil {
		return err
	}
	l.begin(stepStop.ID)
	var running []string
	for n, status := range statuses {
		if status == "Running" {
			running = append(running, n)
		}
	}
	err = each(running, func(n string) error { return l.Lima.Stop(ctx, n) })
	if err != nil {
		return err
	}
	return l.done()
}

// Leave forgets the current task or mock exam, and deletes its VMs. The saved
// cluster stays, so the next task starts fast, and so does the open lab.
func (l *Lab) Leave(ctx context.Context) error {
	step := stepDelete
	step.Title = "Delete the VMs of the lab"
	if err := l.plan(step); err != nil {
		return err
	}
	l.begin(step.ID)
	if err := l.leaveExam(ctx); err != nil {
		return err
	}
	if err := l.clear(ctx); err != nil {
		return err
	}
	// The kubeconfig of the host can be the one of the open lab.
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	if statuses[openFirst] != Running {
		if err := os.Remove(l.Kubeconfig()); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return l.done()
}

// Delete removes every VM of the tool, base VMs included. The best results stay.
func (l *Lab) Delete(ctx context.Context) error {
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	var names []string
	for n := range statuses {
		names = append(names, n)
	}
	if err := l.plan(stepDelete); err != nil {
		return err
	}
	l.begin(stepDelete.ID)
	if err := l.deleteVMs(ctx, names); err != nil {
		return err
	}
	if err := os.Remove(l.Kubeconfig()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	return l.Store.Save(&state.State{Best: st.Best, Seconds: st.Seconds})
}

// SyncKubeconfig copies the admin kubeconfig of the lab to the host. Without a
// cluster there is no file, so kubectl can not reach a cluster by mistake.
func (l *Lab) SyncKubeconfig(ctx context.Context) error { return l.syncFrom(ctx, controlPlane) }

func (l *Lab) syncFrom(ctx context.Context, node string) error {
	out, err := l.output(ctx, node, "if [ -f /etc/kubernetes/admin.conf ]; then cat /etc/kubernetes/admin.conf; fi", nil)
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) == "" {
		if err := os.Remove(l.Kubeconfig()); !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	config, err := hostKubeconfig([]byte(out))
	if err != nil {
		return err
	}
	return os.WriteFile(l.Kubeconfig(), config, 0o600)
}

// hostKubeconfig points a kubeadm kubeconfig to the port that Lima forwards.
func hostKubeconfig(admin []byte) ([]byte, error) {
	var config map[string]any
	if err := yaml.Unmarshal(admin, &config); err != nil {
		return nil, fmt.Errorf("the kubeconfig of the lab: %w", err)
	}
	clusters, _ := config["clusters"].([]any)
	if len(clusters) == 0 {
		return nil, errors.New("the kubeconfig of the lab has no cluster")
	}
	for _, c := range clusters {
		entry, _ := c.(map[string]any)
		cluster, ok := entry["cluster"].(map[string]any)
		if !ok {
			return nil, errors.New("the kubeconfig of the lab has no cluster")
		}
		cluster["server"] = apiServer
		// The certificate has this name, but not the address of the host.
		cluster["tls-server-name"] = "kubernetes"
	}
	// A clear name, so nobody takes the lab for one of their own clusters.
	contexts, _ := config["contexts"].([]any)
	for _, c := range contexts {
		if entry, _ := c.(map[string]any); entry["name"] == config["current-context"] {
			entry["name"] = contextName
		}
	}
	config["current-context"] = contextName
	return yaml.Marshal(config)
}
