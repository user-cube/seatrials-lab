package lima

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// A limactl that does its work, and then fails to stop the shared network. The
// VM called stuck does not change.
const fake = `#!/bin/sh
case "$1" in
list) for vm in "$LIMA_HOME"/*; do printf '{"name":"%s","status":"%s"}\n' "$(basename "$vm")" "$(cat "$vm/status")"; done; exit 0 ;;
stop) [ "$2" = stuck ] || printf Stopped > "$LIMA_HOME/$2/status" ;;
delete) [ "$3" = stuck ] || rm -r "$LIMA_HOME/$3" ;;
esac
echo 'failed to stop usernet "user-v2"' >&2
exit 1
`

func TestStopWritesTheDiskFirst(t *testing.T) {
	bin, calls := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	script := "#!/bin/sh\necho \"$*\" >> " + calls + "\n"
	if err := os.WriteFile(filepath.Join(bin, "limactl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := (Client{Home: t.TempDir()}).Stop(t.Context(), "vm"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	if want := "shell --workdir / vm sync\nstop vm\n"; string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTheSharedNetworkIsAlreadyGone(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "limactl"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	c := Client{Home: t.TempDir()}
	for _, name := range []string{"vm", "stuck"} {
		if err := os.Mkdir(filepath.Join(c.Home, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(c.Home, name, "status"), []byte("Running"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, do := range map[string]func(context.Context, string) error{"stop": c.Stop, "delete": c.Delete} {
		if err := do(t.Context(), "stuck"); err == nil {
			t.Errorf("%s: no error for a VM that did not change", name)
		}
	}
	if err := c.Stop(t.Context(), "vm"); err != nil {
		t.Errorf("stop: %v", err)
	}
	if err := c.Delete(t.Context(), "vm"); err != nil {
		t.Errorf("delete: %v", err)
	}
}
