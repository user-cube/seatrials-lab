package lab

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/user-cube/seatrials-lab/internal/fault"
	"github.com/user-cube/seatrials-lab/internal/progress"
	"github.com/user-cube/seatrials-lab/internal/state"
)

// The tool can break the open lab in a way that the user does not know, and
// then says if it works again.

var (
	stepHealthy = progress.Step{ID: "healthy", Title: "Look at the cluster", Estimate: 2 * time.Second}
	stepBreak   = progress.Step{ID: "break", Title: "Break something", Estimate: 40 * time.Second}
	stepRepair  = progress.Step{ID: "repair", Title: "Repair the cluster", Estimate: 40 * time.Second}
	stepLook    = progress.Step{ID: "look", Title: "See if it works", Estimate: 5 * time.Second}
)

// How long the tool waits for the cluster to be as it wants it. The user can
// check again, so there it is short.
const (
	symptomTime = 3 * time.Minute
	repairTime  = 5 * time.Minute
	lookTime    = 30 * time.Second
)

// Broken is the fault of the open lab, or nil.
func (l *Lab) Broken() (*fault.Fault, *state.Fault, error) {
	st, err := l.Store.Load()
	if err != nil || st.Open == nil || st.Open.Fault == nil {
		return nil, nil, err
	}
	all, err := fault.Load()
	if err != nil {
		return nil, nil, err
	}
	for _, f := range all {
		if f.ID == st.Open.Fault.ID {
			return f, st.Open.Fault, nil
		}
	}
	return nil, nil, fmt.Errorf("this version of the tool does not know the problem of your lab: run \"seatrials open --new\"")
}

// chooseFault takes one that fits the lab, first of the ones that the user did
// not repair yet.
func chooseFault(all []*fault.Fault, st *state.State, id string) (*fault.Fault, error) {
	var fit, fresh []*fault.Fault
	for _, f := range all {
		if !f.Fits(st.Open, hasCilium(st.Open.Tools)) || (id != "" && f.ID != id) {
			continue
		}
		fit = append(fit, f)
		if !slices.Contains(st.Repaired, f.ID) {
			fresh = append(fresh, f)
		}
	}
	if len(fresh) == 0 {
		fresh = fit
	}
	if len(fresh) == 0 {
		return nil, fmt.Errorf("there is no problem %q for this lab", id)
	}
	return fresh[rand.IntN(len(fresh))], nil
}

// OpenBreak breaks the open lab. The id is for tests, and empty for a surprise.
func (l *Lab) OpenBreak(ctx context.Context, id string) error {
	whole, err := l.OpenWhole(ctx)
	if err != nil {
		return err
	}
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	switch {
	case !whole:
		return errors.New("there is no open lab to break: run \"seatrials open\"")
	case st.Open.Empty:
		return errors.New("your open lab started without a cluster: make one with \"seatrials open --new\"")
	case st.Open.Fault != nil:
		return errors.New("your lab is already broken: run \"seatrials break\", or \"seatrials break --undo\"")
	}
	all, err := fault.Load()
	if err != nil {
		return err
	}
	f, err := chooseFault(all, st, id)
	if err != nil {
		return err
	}
	steps, start, err := l.openRunning(ctx, st.Open)
	if err != nil {
		return err
	}
	if err := l.plan(append(steps, stepHealthy, stepBreak)...); err != nil {
		return err
	}
	if err := start(); err != nil {
		return err
	}
	l.begin(stepHealthy.ID)
	if found, ok := l.faultCheck(ctx, fault.Healthy, lookTime, true); !ok {
		return errors.Join(ctx.Err(), fmt.Errorf("your lab already has a problem (%s): repair it first, or make a new one with \"seatrials open --new\"", found))
	}
	if err := l.done(); err != nil {
		return err
	}
	l.begin(stepBreak.ID)
	node := openFirst
	if f.Runs == "node" && st.Open.Workers > 0 {
		node = fmt.Sprintf("%sw%d", openPrefix, 1+rand.IntN(st.Open.Workers))
	}
	// First the state: when something stops here, the user can still undo it.
	if err := l.setFault(&state.Fault{ID: f.ID, Node: node, At: time.Now(), Half: true}); err != nil {
		return err
	}
	_, err = l.output(ctx, node, f.Break, nil, "NODE="+node)
	if err == nil {
		if _, ok := l.faultCheck(ctx, f.Check, symptomTime, false); !ok {
			err = errors.New("the cluster still works")
		}
	}
	if err != nil {
		return errors.Join(ctx.Err(), fmt.Errorf("the lab did not break as it should: %w\nTo put it back: seatrials break --undo", err))
	}
	// The time of the user starts now.
	if err := l.setFault(&state.Fault{ID: f.ID, Node: node, At: time.Now()}); err != nil {
		return err
	}
	return l.done()
}

// OpenLook says if the problem is gone. When it is, the application of the
// fault goes away too, and the fault counts as repaired.
func (l *Lab) OpenLook(ctx context.Context) (found string, fixed bool, err error) {
	return l.endFault(ctx, false)
}

// OpenUndo repairs the problem for the user.
func (l *Lab) OpenUndo(ctx context.Context) error {
	found, fixed, err := l.endFault(ctx, true)
	if err == nil && !fixed {
		err = fmt.Errorf("the lab does not work yet: %s\nTo start again: seatrials open --new", found)
	}
	return err
}

func (l *Lab) endFault(ctx context.Context, undo bool) (found string, fixed bool, err error) {
	f, now, err := l.Broken()
	if err != nil {
		return "", false, err
	}
	if f == nil {
		return "", false, ErrNotBroken
	}
	st, err := l.Store.Load()
	if err != nil {
		return "", false, err
	}
	steps, start, err := l.openRunning(ctx, st.Open)
	if err != nil {
		return "", false, err
	}
	if now.Half && !undo {
		return "", false, ErrHalfBroken
	}
	wait, script := lookTime, f.Check
	if now.Half {
		script = fault.Healthy // its application can be missing
	}
	if undo {
		steps, wait = append(steps, stepRepair), repairTime
	}
	if err := l.plan(append(steps, stepLook)...); err != nil {
		return "", false, err
	}
	if err := start(); err != nil {
		return "", false, err
	}
	if undo {
		l.begin(stepRepair.ID)
		// A part of the problem can be gone already, so an error is not the end:
		// the check decides.
		_, _ = l.output(ctx, now.Node, f.Fix, nil, "NODE="+now.Node)
		if err := l.done(); err != nil {
			return "", false, err
		}
	}
	l.begin(stepLook.ID)
	if found, fixed = l.faultCheck(ctx, script, wait, true); !fixed {
		return found, false, ctx.Err()
	}
	if _, err := l.output(ctx, openFirst, fault.Cleanup, nil); err != nil {
		return "", false, err
	}
	if err := l.setFault(nil); err != nil {
		return "", false, err
	}
	if !undo {
		st, err := l.Store.Load()
		if err != nil {
			return "", false, err
		}
		if !slices.Contains(st.Repaired, f.ID) {
			st.Repaired = append(st.Repaired, f.ID)
		}
		if err := l.Store.Save(st); err != nil {
			return "", false, err
		}
	}
	return "", true, l.done()
}

// ErrNotBroken is for the commands that need a problem in the open lab.
var ErrNotBroken = errors.New("nothing is broken on purpose: run \"seatrials break\"")

// ErrHalfBroken is for a problem that stopped before its end.
var ErrHalfBroken = errors.New("the tool stopped before it broke your lab completely: run \"seatrials break --undo\"")

// NextHint shows one more hint of the problem.
func (l *Lab) NextHint() error {
	f, now, err := l.Broken()
	if err != nil {
		return err
	}
	if f == nil {
		return ErrNotBroken
	}
	now.Hints = min(len(f.Hints), now.Hints+1)
	return l.setFault(now)
}

// openRunning gives the steps that start the open lab, and what runs them.
// There are none when it already runs.
func (l *Lab) openRunning(ctx context.Context, o *state.Open) ([]progress.Step, func() error, error) {
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return nil, nil, err
	}
	if !slices.ContainsFunc(OpenNodes(o), func(n OpenNode) bool { return statuses[n.Name] != "Running" }) {
		return nil, func() error { return nil }, nil
	}
	steps, stop, err := l.pause(ctx, false)
	if err != nil {
		return nil, nil, err
	}
	again := l.openStartSteps(o)
	return slices.Concat(steps, again), func() error {
		if err := stop(); err != nil {
			return err
		}
		return l.openStart(ctx, o, again)
	}, nil
}

// faultCheck runs a check on the first master until its result is the wanted
// one. It gives the last thing that the check found.
func (l *Lab) faultCheck(ctx context.Context, script string, limit time.Duration, want bool) (found string, ok bool) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	for {
		out, err := l.Lima.Script(ctx, openFirst, script, []string{"KUBECONFIG=/etc/kubernetes/admin.conf"}, io.Discard)
		if ctx.Err() == nil {
			if (err == nil) == want {
				return "", true
			}
			if text := strings.TrimSpace(out); text != "" {
				found = text[strings.LastIndex(text, "\n")+1:]
			}
		}
		select {
		case <-ctx.Done():
			if found == "" {
				found = "no answer"
			}
			return found, false
		case <-time.After(2 * time.Second):
		}
	}
}

func (l *Lab) setFault(f *state.Fault) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if st.Open == nil {
		return errors.New("there is no open lab")
	}
	st.Open.Fault = f
	return l.Store.Save(st)
}
