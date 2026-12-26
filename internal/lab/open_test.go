package lab

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/user-cube/seatrials-lab/internal/lima"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/tasks"
)

// A limactl that keeps the status of each VM in a file, and writes down the
// scripts that join a node.
const fakeOpen = `#!/bin/sh
cd "$LIMA_HOME" || exit 1
case "$1" in
list) for f in */status; do [ -f "$f" ] && printf '{"name":"%s","status":"%s"}\n' "${f%/status}" "$(cat "$f")"; done; exit 0 ;;
create) mkdir -p "$4" && printf Stopped > "$4/status" ;;
clone) [ "$(cat "$3/status")" = Stopped ] && mkdir "$4" && printf Stopped > "$4/status" && echo "$*" > "$4/clone" && { [ ! -f "$3/work" ] || cp "$3/work" "$4/work"; } ;;
rename) mv "$3" "$4" ;;
stop) printf Stopped > "$2/status" ;;
start) printf Running > "$3/status" ;;
delete) rm -r "$3" ;;
shell)
  script=$(cat)
  case "$script" in
  *'kubeadm init'*) echo 'kubeadm join it'; echo secret ;;
  *'read -ra command'*) echo "$4 $*" | grep -o "^[^ ]*\|KEY=[a-z]*" | paste -sd' ' - >> joins ;;
  *falco.deb*) echo "$4:falco" >> tools ;;
  *'delete namespace tidepool'*) ;;
  # The scripts of the faults have a node, and their checks do not.
  *tidepool*) case "$*" in
    *NODE=*) if [ -f broken ]; then rm broken; else touch broken; fi ;;
    *) if [ -f broken ]; then echo "it does not work"; exit 1; fi ;;
    esac ;;
  *'taint nodes'*) echo "$4 taint" >> joins ;;
  esac ;;
esac
`

func newOpenTest(t *testing.T) *Lab {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "limactl"), []byte(fakeOpen), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	all, err := task.Load(tasks.FS, Nodes)
	if err != nil {
		t.Fatal(err)
	}
	// The usual folder for tests is too long for the name of a save.
	home, err := os.MkdirTemp("/tmp", "lab")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	l := &Lab{Lima: lima.Client{Home: home}, Store: state.Store{Dir: t.TempDir()}, Tasks: all, Progress: quiet{}}
	network := filepath.Join(l.Lima.Home, "_networks", "user-v2")
	if err := os.MkdirAll(network, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(network, "usernet_user-v2.pid"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return l
}

func running(t *testing.T, l *Lab) []string {
	t.Helper()
	statuses, err := l.Lima.Statuses(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for n, s := range statuses {
		if s == "Running" {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	return names
}

func TestOpenLab(t *testing.T) {
	l := newOpenTest(t)
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	same := func(want ...string) {
		t.Helper()
		if got := running(t, l); !slices.Equal(got, want) {
			t.Errorf("running %q, want %q", got, want)
		}
	}

	ok(l.OpenNew(t.Context(), &state.Open{Masters: 3, Workers: 1}))
	same("open-cp1", "open-cp2", "open-cp3", "open-lb", "open-w1")
	if whole, err := l.OpenWhole(t.Context()); err != nil || !whole {
		t.Errorf("the lab is not whole: %v", err)
	}
	raw, _ := os.ReadFile(filepath.Join(l.Lima.Home, "joins"))
	if want := "open-cp2 KEY=secret\nopen-cp3 KEY=secret\nopen-w1 KEY=\n"; string(raw) != want {
		t.Errorf("the nodes joined like this:\n%s", raw)
	}
	// Only the load balancer gives its API to the computer, and it has no Kubernetes.
	for name, want := range map[string]bool{"open-lb": false, "open-cp1": true, "open-w1": true} {
		raw, _ := os.ReadFile(filepath.Join(l.Lima.Home, name, "clone"))
		if got := strings.Contains(string(raw), "portForwards"); got != want {
			t.Errorf("%s: %s", name, raw)
		}
		if strings.Contains(string(raw), "base-empty") == want {
			t.Errorf("%s comes from the wrong base: %s", name, raw)
		}
	}

	// A lab of the tasks stops the open lab, and keeps it. And the other way.
	ok(l.Fresh(t.Context(), task.LabEmpty))
	same("lab-cp", "lab-w1")
	ok(l.OpenAgain(t.Context()))
	same("open-cp1", "open-cp2", "open-cp3", "open-lb", "open-w1")
	ok(l.Up(t.Context(), task.LabEmpty))
	same("lab-cp", "lab-w1")
	if names, err := l.Reachable(); err != nil || !slices.Contains(names, "open-cp3") || !slices.Contains(names, "lab-w1") {
		t.Errorf("got %q, %v", names, err)
	}

	// A new one takes the place of the old one. Without workers, the masters take Pods.
	ok(os.Remove(filepath.Join(l.Lima.Home, "joins")))
	ok(l.OpenNew(t.Context(), &state.Open{Masters: 1}))
	same("open-cp1")
	if raw, _ := os.ReadFile(filepath.Join(l.Lima.Home, "joins")); string(raw) != "open-cp1 taint\n" {
		t.Errorf("got %q", raw)
	}
	ok(l.OpenNew(t.Context(), &state.Open{Masters: 1, Workers: 2, Empty: true}))
	if raw, _ := os.ReadFile(filepath.Join(l.Lima.Home, "open-cp1", "clone")); !strings.Contains(string(raw), "base-empty") {
		t.Errorf("a lab without a cluster comes from %s", raw)
	}
	ok(l.OpenDelete(t.Context()))
	statuses, err := l.Lima.Statuses(t.Context())
	ok(err)
	if len(openVMs(statuses)) > 0 || statuses["lab-cp"] == "" || statuses["base-node"] == "" {
		t.Errorf("got %v", statuses)
	}
}

// A lab that stopped in the middle is not one that can start again.
func TestOpenLabThatDidNotFinish(t *testing.T) {
	l := newOpenTest(t)
	if err := l.Store.Save(&state.State{Open: &state.Open{Masters: 1}}); err != nil {
		t.Fatal(err)
	}
	if whole, err := l.OpenWhole(t.Context()); err != nil || whole {
		t.Errorf("whole %t, %v", whole, err)
	}
}

func TestOpenShape(t *testing.T) {
	for _, c := range []struct {
		masters, workers, memory int
		valid                    bool
	}{{1, 0, 2, true}, {1, 1, 4, true}, {3, 2, 11, true}, {5, 10, 31, true}, {0, 1, 0, false}, {2, 1, 0, false}, {7, 0, 0, false}, {1, 11, 0, false}, {1, -1, 0, false}} {
		o := &state.Open{Masters: c.masters, Workers: c.workers}
		if err := ValidOpen(o); (err == nil) != c.valid {
			t.Errorf("%+v: %v", o, err)
		}
		if c.valid && OpenMemory(o) != c.memory {
			t.Errorf("%+v: %d GB, want %d", o, OpenMemory(o), c.memory)
		}
	}
	addresses := map[string]bool{}
	nodes := OpenNodes(&state.Open{Masters: MaxMasters, Workers: MaxWorkers})
	for _, n := range nodes {
		addresses[n.Address] = true
	}
	if len(addresses) != 16 {
		t.Errorf("%d addresses for %d nodes", len(addresses), len(nodes))
	}
	if o := (&state.Open{Masters: 3, Workers: 5}); TooMuch(o, 32) || !TooMuch(o, 24) || TooMuch(o, 0) {
		t.Error("17 GB fit in 32, and not in 24")
	}
	for tools, want := range map[string]int{"": 7, "helm,argocd,flux": 7, "argocd,kyverno,prometheus": 10, "argocd,argo-workflows": 10} {
		if got := OpenMemory(&state.Open{Masters: 3, Tools: tools}); got != want {
			t.Errorf("%q: %d GB, want %d", tools, got, want)
		}
	}
}

// The tools are the ones of the tasks. A new version must go to both places.
// No task uses the scripts in alone.
func TestToolsMatchTheTasks(t *testing.T) {
	var all strings.Builder
	err := fs.WalkDir(tasks.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".sh") {
			raw, err := fs.ReadFile(tasks.FS, path)
			all.Write(raw)
			return err
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	pinned := regexp.MustCompile(`[0-9a-f]{64}|version[= ]v?[0-9.]+|image: \S+|/v[0-9.]+/`)
	alone := []string{"argocd", "argocd-cli", "argo-workflows", "argo-cli", "argo-events", "kyverno-cli", "prometheus", "backstage"}
	used := map[string]bool{}
	for _, tool := range Tools {
		for _, name := range slices.Concat(tool.Nodes, tool.Masters, tool.Cluster) {
			used[name+".sh"] = true
			raw, err := toolScripts.ReadFile("tools/" + name + ".sh")
			if err != nil {
				t.Error(err)
			}
			for _, p := range pinned.FindAllString(string(raw), -1) {
				if !slices.Contains(alone, name) && !strings.Contains(all.String(), p) {
					t.Errorf("%s has %q, and no task has it", name, p)
				}
			}
		}
	}
	files, _ := toolScripts.ReadDir("tools")
	if len(files) != len(used) {
		t.Errorf("%d scripts, and the tools use %d", len(files), len(used))
	}
}

func TestOpenLabWithTools(t *testing.T) {
	l := newOpenTest(t)
	want := &state.Open{Masters: 1, Workers: 1, Tools: "helm,falco"}
	if err := l.OpenNew(t.Context(), want); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(l.Lima.Home, "tools"))
	got := strings.Fields(string(raw))
	slices.Sort(got)
	if !slices.Equal(got, []string{"open-cp1:falco", "open-w1:falco"}) {
		t.Errorf("falco runs on %q", got)
	}
	st, err := l.Store.Load()
	if err != nil || !st.Open.Same(want) || st.Open.Same(&state.Open{Masters: 1, Workers: 1}) {
		t.Errorf("got %+v, %v", st.Open, err)
	}
}

func TestParseTools(t *testing.T) {
	for list, want := range map[string]string{
		"":                    "",
		"falco,helm":          "helm,falco",
		"Falco, falco":        "falco",
		"traefik":             "gateway-api,traefik",
		"cks,helm":            "helm,falco,gvisor,kube-bench,trivy,bom",
		"cka,ckad":            "helm,metrics-server,storage,gateway-api,traefik",
		"ckne,metrics-server": "cilium,metrics-server,gateway-api,istio",
		"prometheus":          "helm,prometheus",
		"cgoa,kca":            "helm,argocd,flux,kyverno",
		"cnpe":                "helm,argocd,argo-rollouts,tekton,crossplane,kyverno,prometheus",
	} {
		if got, err := ParseTools(list); err != nil || got != want {
			t.Errorf("%q: got %q, %v", list, got, err)
		}
	}
	if _, err := ParseTools("helm,vault"); err == nil || !strings.Contains(err.Error(), "vault") {
		t.Errorf("got %v", err)
	}
	if _, err := ParseTools("lfcs"); err == nil || !strings.Contains(err.Error(), "--empty") {
		t.Errorf("got %v", err)
	}
	for _, set := range Toolsets {
		if got, err := ParseTools(set.Tools); err != nil || got != set.Tools {
			t.Errorf("%v: %q is not in the order of Tools: %q, %v", set.Exams, set.Tools, got, err)
		}
	}
}

func TestOpenVersion(t *testing.T) {
	l := newOpenTest(t)
	from := func(node string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(l.Lima.Home, node, "clone"))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Fields(string(raw))[2]
	}
	older := Versions[1]
	for _, c := range []struct{ version, base string }{{older, "base-node-" + older}, {"", "base-node"}, {K8sMinor, "base-node"}, {older, "base-node-" + older}} {
		if err := l.OpenNew(t.Context(), &state.Open{Masters: 1, Workers: 1, Version: c.version}); err != nil {
			t.Fatal(err)
		}
		if got := from("open-w1"); got != c.base {
			t.Errorf("version %q comes from %s", c.version, got)
		}
	}
	// Both bases stay, so another version does not install the first one again.
	for _, v := range Versions[:2] {
		if ready, err := l.nodeBaseReady(t.Context(), v); err != nil || !ready {
			t.Errorf("the base of %s is not there: %v", v, err)
		}
	}
	st, err := l.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if st.Open.Version != older || st.Open.Same(&state.Open{Masters: 1, Workers: 1, Version: K8sMinor}) {
		t.Errorf("got %+v", st.Open)
	}
	for file, text := range map[string]string{"README.md": "Kubernetes %s, %s or %s", "docs/guide.md": "takes %s, %s or %s"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", file))
		if err != nil {
			t.Fatal(err)
		}
		if want := fmt.Sprintf(text, Versions[0], Versions[1], Versions[2]); !strings.Contains(string(raw), want) {
			t.Errorf("%s does not say %q", file, want)
		}
	}
	// An open lab from before the choice has no version.
	if !(&state.Open{Masters: 1}).Same(&state.Open{Masters: 1, Version: "1.37"}) {
		t.Error("an old open lab is not the same")
	}
	for text, want := range map[string]string{"": K8sMinor, "v" + older: older, older + ".1": "", "2": ""} {
		if got, err := ParseVersion(text); got != want || (err == nil) != (want != "") {
			t.Errorf("%q is %q, %v", text, got, err)
		}
	}
}
