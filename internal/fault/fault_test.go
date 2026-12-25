package fault

import (
	"regexp"
	"strings"
	"testing"

	"github.com/user-cube/seatrials-lab/internal/state"
)

func TestFaults(t *testing.T) {
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	titles := map[string]bool{}
	for _, f := range all {
		if titles[f.Title] || strings.HasSuffix(f.Title, ".") {
			t.Errorf("%s: the title is not good: %q", f.ID, f.Title)
		}
		titles[f.Title] = true
		if !strings.HasSuffix(f.Symptom, ".") || !strings.HasPrefix(f.Solution, "# ") || !strings.Contains(f.Solution, "Read more: ") {
			t.Errorf("%s: the symptom or the solution is not complete", f.ID)
		}
		// The symptom must not give the problem away.
		if regexp.MustCompile(`(?i)kubelet|containerd|scheduler|etcd|dns|proxy|taint|quota|webhook|policy|targetPort`).MatchString(f.Symptom) {
			t.Errorf("%s: the symptom says what the problem is", f.ID)
		}
		if f.Runs == "node" && strings.Contains(f.Break, "KUBECONFIG") {
			t.Errorf("%s: a worker has no kubeconfig", f.ID)
		}
	}
	// Each lab with a cluster has some of them.
	for _, c := range []struct {
		open   state.Open
		cilium bool
		want   int
	}{
		{state.Open{Masters: 1, Workers: 1}, false, len(all)},
		{state.Open{Masters: 1}, false, len(all) - 1},
		{state.Open{Masters: 1, Workers: 1}, true, len(all) - 1},
		{state.Open{Masters: 3, Workers: 1}, false, len(all) - 3},
		{state.Open{Masters: 1, Empty: true}, false, 0},
	} {
		got := 0
		for _, f := range all {
			if f.Fits(&c.open, c.cilium) {
				got++
			}
		}
		if got != c.want {
			t.Errorf("%+v with Cilium %v has %d faults, want %d", c.open, c.cilium, got, c.want)
		}
	}
}
