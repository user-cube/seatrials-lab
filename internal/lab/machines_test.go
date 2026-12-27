package lab

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user-cube/seatrials-lab/internal/lima"
)

func TestMachines(t *testing.T) {
	bin, home := t.TempDir(), t.TempDir()
	list := `#!/bin/sh
echo '{"name":"open-cp1","status":"Stopped","memory":2147483648}'
echo '{"name":"lab-w1","status":"Running","memory":2147483648}'
echo '{"name":"lab-cp","status":"Running","memory":3221225472}'
echo '{"name":"base-empty-lab-cp","status":"Stopped","memory":2147483648}'
echo '{"name":"base-node-new","status":"Running","memory":1073741824}'
`
	if err := os.WriteFile(filepath.Join(bin, "limactl"), []byte(list), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	m, err := (&Lab{Lima: lima.Client{Home: home}}).Machines(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Tasks) != 2 || m.Tasks[0].Name != "lab-cp" || len(m.Open) != 1 || len(m.Other) != 1 || m.Other[0].Name != "base-node-new" {
		t.Errorf("got %+v", m)
	}
	if got := m.Memory(); got != 6 {
		t.Errorf("the VMs use up to %v GB, want 6", got)
	}
	// Without a folder there are no VMs, and it does not need limactl.
	t.Setenv("PATH", "")
	m, err = (&Lab{Lima: lima.Client{Home: filepath.Join(home, "none")}}).Machines(t.Context())
	if err != nil || len(m.Tasks) != 0 {
		t.Errorf("got %+v, %v, want nothing", m, err)
	}
}
