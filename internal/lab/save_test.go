package lab

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/user-cube/seatrials-lab/internal/state"
)

func TestSaves(t *testing.T) {
	l := newOpenTest(t)
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// The file "work" goes with a VM, and its clones have a copy.
	work := func(node string) string { return filepath.Join(l.Lima.Home, node, "work") }
	write := func(text string) {
		t.Helper()
		for _, n := range []string{"open-cp1", "open-w1"} {
			ok(os.WriteFile(work(n), []byte(text), 0o644))
		}
	}
	reads := func(node, want string) {
		t.Helper()
		if raw, _ := os.ReadFile(work(node)); string(raw) != want {
			t.Errorf("%s has %q, want %q", node, raw, want)
		}
	}
	same := func(want ...string) {
		t.Helper()
		if got := running(t, l); !slices.Equal(got, want) {
			t.Errorf("running %q, want %q", got, want)
		}
	}
	if err := l.OpenSave(t.Context(), "one"); err == nil {
		t.Error("it saves a lab that does not exist")
	}

	ok(l.OpenNew(t.Context(), &state.Open{Masters: 1, Workers: 1, Tools: "helm"}))
	write("first")
	ok(l.OpenSave(t.Context(), "one"))
	same("open-cp1", "open-w1")
	write("second")
	ok(l.OpenSave(t.Context(), "one-w1")) // the start of its VMs is the same
	write("third")

	ok(l.OpenRestore(t.Context(), "one"))
	same("open-cp1", "open-w1")
	reads("open-w1", "first")
	ok(l.OpenRestore(t.Context(), "one-w1"))
	reads("open-w1", "second")

	// A stopped lab stays stopped, and a save takes the place of the old one.
	ok(l.Down(t.Context()))
	ok(l.OpenSave(t.Context(), "one"))
	same()
	reads("save-one-w1", "second")

	// A save stays without its lab, and brings its shape back.
	ok(l.OpenNew(t.Context(), &state.Open{Masters: 3}))
	ok(l.OpenDelete(t.Context()))
	ok(l.OpenRestore(t.Context(), "one"))
	same("open-cp1", "open-w1")
	st, err := l.Store.Load()
	ok(err)
	if !st.Open.Ready || !st.Open.Same(&state.Open{Masters: 1, Workers: 1, Tools: "helm"}) {
		t.Errorf("got %+v", st.Open)
	}

	ok(l.OpenForget(t.Context(), "one"))
	st, err = l.Store.Load()
	ok(err)
	if got := slices.Collect(maps.Keys(st.Saves)); !slices.Equal(got, []string{"one-w1"}) {
		t.Errorf("the saves are %q", got)
	}
	statuses, err := l.Lima.Statuses(t.Context())
	ok(err)
	if statuses["save-one-cp1"] != "" || statuses["save-one-w1-cp1"] == "" || statuses["open-cp1"] == "" {
		t.Errorf("got %v", statuses)
	}
	if err := l.OpenRestore(t.Context(), "one"); err == nil || !strings.Contains(err.Error(), "use one-w1") {
		t.Errorf("got %v", err)
	}
}

func TestValidSave(t *testing.T) {
	for name, valid := range map[string]bool{"a": true, "before-upgrade": true, "v1": true, "": false, "-a": false, "a-": false, "Upgrade": false, "a b": false, "a/b": false, "a-name-of-21-letters-": false, "a-name-of-20-letters": true} {
		if err := ValidSave(name); (err == nil) != valid {
			t.Errorf("%q: %v", name, err)
		}
	}
}

func TestSaveThatFails(t *testing.T) {
	l := newOpenTest(t)
	if err := l.OpenNew(t.Context(), &state.Open{Masters: 1, Workers: 1}); err != nil {
		t.Fatal(err)
	}
	// Something is in the place of one of the copies, so its clone fails.
	if err := os.WriteFile(filepath.Join(l.Lima.Home, "save-one-w1"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := l.OpenSave(t.Context(), "one"); err == nil || !strings.Contains(err.Error(), "your lab runs as before") {
		t.Errorf("got %v", err)
	}
	if got := running(t, l); !slices.Equal(got, []string{"open-cp1", "open-w1"}) {
		t.Errorf("running %q", got)
	}
	if _, err := os.Stat(filepath.Join(l.Lima.Home, "save-one-cp1")); err == nil {
		t.Error("a part of the save stays")
	}
	st, err := l.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Saves) != 0 {
		t.Errorf("got %v", st.Saves)
	}

	// The name does not fit in the path of a socket: nothing stops.
	nodes := OpenNodes(st.Open)
	long := &Lab{Lima: l.Lima}
	long.Lima.Home = "/" + strings.Repeat("h", 60)
	if got := long.saveRoom(nodes); got != 6 {
		t.Errorf("room for %d", got)
	}
}
