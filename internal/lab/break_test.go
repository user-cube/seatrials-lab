package lab

import (
	"errors"
	"slices"
	"testing"

	"github.com/user-cube/seatrials-lab/internal/fault"
	"github.com/user-cube/seatrials-lab/internal/state"
)

func TestBreak(t *testing.T) {
	l := newOpenTest(t)
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	load := func() *state.State {
		t.Helper()
		st, err := l.Store.Load()
		ok(err)
		return st
	}
	if l.OpenBreak(t.Context(), "") == nil {
		t.Error("it breaks a lab that does not exist")
	}
	if _, _, err := l.OpenLook(t.Context()); !errors.Is(err, ErrNotBroken) {
		t.Errorf("got %v", err)
	}
	ok(l.OpenNew(t.Context(), &state.Open{Masters: 1, Workers: 2}))
	ok(l.OpenBreak(t.Context(), "runtime-stopped"))
	f, now, err := l.Broken()
	ok(err)
	if f.ID != "runtime-stopped" || !slices.Contains([]string{"open-w1", "open-w2"}, now.Node) {
		t.Errorf("got %s on %s", f.ID, now.Node)
	}
	if l.OpenBreak(t.Context(), "") == nil {
		t.Error("it breaks a broken lab")
	}
	for range 3 {
		ok(l.NextHint())
	}
	if got := load().Open.Fault.Hints; got != len(f.Hints) {
		t.Errorf("%d hints", got)
	}
	// A save keeps the problem, and a new lab does not have it.
	ok(l.OpenSave(t.Context(), "broken"))
	ok(l.OpenUndo(t.Context()))
	if st := load(); st.Open.Fault != nil || len(st.Repaired) != 0 {
		t.Errorf("after the undo: %+v, %v", st.Open.Fault, st.Repaired)
	}
	ok(l.OpenRestore(t.Context(), "broken"))
	if load().Open.Fault == nil {
		t.Error("the save lost the problem")
	}
	again := *load().Open
	ok(l.OpenNew(t.Context(), &again))
	if load().Open.Fault != nil {
		t.Error("a new lab has the old problem")
	}

	// A problem that stopped in the middle does not count as repaired.
	ok(l.setFault(&state.Fault{ID: "quota", Node: "open-cp1", Half: true}))
	if _, fixed, err := l.OpenLook(t.Context()); fixed || !errors.Is(err, ErrHalfBroken) {
		t.Errorf("half a problem: %v, %v", fixed, err)
	}
	ok(l.setFault(nil))

	// The user repairs it, also when the lab was stopped.
	ok(l.OpenBreak(t.Context(), "quota"))
	ok(l.Down(t.Context()))
	_, now, err = l.Broken()
	ok(err)
	ok(l.OpenAgain(t.Context()))
	_, err = l.output(t.Context(), now.Node, f.Fix, nil, "NODE="+now.Node) // any fix, in the fake one
	ok(err)
	if found, fixed, err := l.OpenLook(t.Context()); err != nil || !fixed {
		t.Errorf("not repaired: %q, %v", found, err)
	}
	if st := load(); st.Open.Fault != nil || !slices.Equal(st.Repaired, []string{"quota"}) {
		t.Errorf("after the repair: %+v, %v", st.Open.Fault, st.Repaired)
	}
}

func TestChooseFault(t *testing.T) {
	all, err := fault.Load()
	if err != nil {
		t.Fatal(err)
	}
	st := &state.State{Open: &state.Open{Masters: 1, Workers: 1}}
	// Each one comes once before any of them comes again.
	for range all {
		f, err := chooseFault(all, st, "")
		if err != nil || slices.Contains(st.Repaired, f.ID) {
			t.Fatalf("got %v, %v after %v", f, err, st.Repaired)
		}
		st.Repaired = append(st.Repaired, f.ID)
	}
	if f, err := chooseFault(all, st, ""); err != nil || f == nil {
		t.Errorf("there is nothing after the last one: %v", err)
	}
	st.Open = &state.Open{Masters: 3}
	if _, err := chooseFault(all, st, "etcd-certificate"); err == nil {
		t.Error("etcd can not break with three masters")
	}
}
