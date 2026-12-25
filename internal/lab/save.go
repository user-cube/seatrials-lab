package lab

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/user-cube/seatrials-lab/internal/progress"
	"github.com/user-cube/seatrials-lab/internal/state"
)

// A save is a copy of the VMs of the open lab, to go back to. It stays until
// the user deletes it, also when the open lab goes away.

const savePrefix = "save-"

// A long name would make the path of a socket of the VM too long.
var saveName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,18}[a-z0-9])?$`)

// ValidSave explains what is wrong with the name of a save.
func ValidSave(name string) error {
	if !saveName.MatchString(name) {
		return fmt.Errorf("%q can not be a name: use up to 20 lowercase letters, digits and hyphens, such as before-upgrade", name)
	}
	return nil
}

// savedVM is the copy of one VM of the open lab.
func savedVM(name, node string) string {
	return savePrefix + name + "-" + strings.TrimPrefix(node, openPrefix)
}

// savedVMs finds the copies of a save, also of one that did not finish. One
// name can be the start of another, so the end of the VM decides.
func savedVMs(statuses map[string]string, name string) []string {
	var names []string
	for n := range statuses {
		if rest, ok := strings.CutPrefix(n, savePrefix+name+"-"); ok && saveEnd.MatchString(rest) {
			names = append(names, n)
		}
	}
	return names
}

// saveRoom is how long a name can be: the path of the socket of a VM has a
// limit of 104 bytes on macOS and 108 on Linux, and Lima checks it.
func (l *Lab) saveRoom(nodes []OpenNode) int {
	room := 20
	for _, n := range nodes {
		room = min(room, 103-len(filepath.Join(l.Lima.Home, savedVM("", n.Name), "ssh.sock.1234567890123456")))
	}
	return room
}

var saveEnd = regexp.MustCompile(`^(lb|(cp|w)[0-9]+)$`)

var (
	stepSaveStop = progress.Step{ID: "save-stop", Title: "Stop the VMs", Estimate: 20 * time.Second}
	stepSaveCopy = progress.Step{ID: "save-copy", Title: "Copy the disks", Estimate: 5 * time.Second}
	stepRestore  = progress.Step{ID: "restore", Title: "Put the copy in its place", Estimate: 5 * time.Second}
)

// SaveOf finds a save, or says which ones there are.
func SaveOf(st *state.State, name string) (*state.Save, error) {
	if s := st.Saves[name]; s != nil {
		return s, nil
	}
	if len(st.Saves) == 0 {
		return nil, fmt.Errorf("there is no save %q. To make one: seatrials open --save %s", name, name)
	}
	return nil, fmt.Errorf("there is no save %q: use %s", name, strings.Join(slices.Sorted(maps.Keys(st.Saves)), ", "))
}

// OpenSave copies the VMs of the open lab, in the place of an older save with
// the same name. The lab runs again at the end if it was running.
func (l *Lab) OpenSave(ctx context.Context, name string) error {
	if err := ValidSave(name); err != nil {
		return err
	}
	whole, err := l.OpenWhole(ctx)
	if err != nil {
		return err
	}
	if !whole {
		return errors.New("there is no open lab to save: run \"seatrials open\"")
	}
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	nodes := OpenNodes(st.Open)
	if room := l.saveRoom(nodes); len(name) > room {
		return fmt.Errorf("the name %q is too long for the folder of the lab: use up to %d characters", name, max(room, 0))
	}
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	var running []string
	for _, n := range nodes {
		if statuses[n.Name] == "Running" {
			running = append(running, n.Name)
		}
	}
	steps := []progress.Step{stepSaveCopy}
	again := l.openStartSteps(st.Open)
	if len(running) > 0 {
		steps = slices.Concat([]progress.Step{stepSaveStop}, steps, again)
	}
	if err := l.plan(steps...); err != nil {
		return err
	}
	if len(running) > 0 {
		l.begin(stepSaveStop.ID)
		if err := each(running, func(n string) error { return l.Lima.Stop(ctx, n) }); err != nil {
			return err
		}
		if err := l.done(); err != nil {
			return err
		}
	}
	l.begin(stepSaveCopy.ID)
	// Until every copy is there, the save does not exist.
	if err := l.setSave(name, nil); err != nil {
		return err
	}
	if err := l.deleteVMs(ctx, savedVMs(statuses, name)); err != nil {
		return err
	}
	err = each(nodes, func(n OpenNode) error { return l.Lima.Clone(ctx, n.Name, savedVM(name, n.Name)) })
	if err != nil {
		// A full disk is the usual reason: free the space, and give the lab back.
		clean := context.WithoutCancel(ctx)
		if after, e := l.Lima.Statuses(clean); e == nil {
			_ = l.deleteVMs(clean, savedVMs(after, name))
		}
		if e := l.Lima.StartAll(ctx, running); e != nil {
			return fmt.Errorf("%w\nThere is no save, and your lab is stopped with your work in it. To start it: seatrials open", err)
		}
		return fmt.Errorf("%w\nThere is no save, and your lab runs as before", err)
	}
	if err := l.setSave(name, &state.Save{Open: *st.Open, At: time.Now()}); err != nil {
		return err
	}
	if err := l.done(); err != nil {
		return err
	}
	if len(running) == 0 {
		return nil
	}
	return l.openStart(ctx, st.Open, again)
}

// OpenRestore puts a save in the place of the open lab, and starts it. The
// save stays, to go back to it again.
func (l *Lab) OpenRestore(ctx context.Context, name string) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	save, err := SaveOf(st, name)
	if err != nil {
		return err
	}
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	nodes := OpenNodes(&save.Open)
	for _, n := range nodes {
		if statuses[savedVM(name, n.Name)] == "" {
			return fmt.Errorf("the save %q is not complete: its VM %s is gone", name, savedVM(name, n.Name))
		}
	}
	steps, stop, err := l.pause(ctx, false)
	if err != nil {
		return err
	}
	next := save.Open
	again := l.openStartSteps(&next)
	if err := l.plan(slices.Concat(steps, []progress.Step{stepRestore}, again)...); err != nil {
		return err
	}
	if err := stop(); err != nil {
		return err
	}
	l.begin(stepRestore.ID)
	next.Ready = false
	if err := l.setOpen(&next); err != nil {
		return err
	}
	if err := l.deleteVMs(ctx, openVMs(statuses)); err != nil {
		return err
	}
	err = each(nodes, func(n OpenNode) error { return l.Lima.Clone(ctx, savedVM(name, n.Name), n.Name) })
	if err != nil {
		return err
	}
	next.Ready = true
	if err := l.setOpen(&next); err != nil {
		return err
	}
	if err := l.done(); err != nil {
		return err
	}
	return l.openStart(ctx, &next, again)
}

// OpenForget deletes a save. The open lab stays.
func (l *Lab) OpenForget(ctx context.Context, name string) error {
	statuses, err := l.Lima.Statuses(ctx)
	if err != nil {
		return err
	}
	step := stepDelete
	step.Title = "Delete the save " + name
	if err := l.plan(step); err != nil {
		return err
	}
	l.begin(step.ID)
	if err := l.setSave(name, nil); err != nil {
		return err
	}
	if err := l.deleteVMs(ctx, savedVMs(statuses, name)); err != nil {
		return err
	}
	return l.done()
}

func (l *Lab) setSave(name string, s *state.Save) error {
	st, err := l.Store.Load()
	if err != nil {
		return err
	}
	if s == nil {
		delete(st.Saves, name)
	} else {
		if st.Saves == nil {
			st.Saves = map[string]*state.Save{}
		}
		st.Saves[name] = s
	}
	return l.Store.Save(st)
}
