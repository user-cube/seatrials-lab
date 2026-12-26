package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/state"
)

func TestOpenForm(t *testing.T) {
	var m tea.Model = newOpenModel(state.Open{Masters: 1, Workers: 1}, 16)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 90, Height: 20})
	press := func(keys ...rune) (cmd tea.Cmd) {
		for _, k := range keys {
			m, cmd = m.Update(tea.KeyPressMsg{Code: k})
		}
		return cmd
	}
	shows := func(want ...string) {
		t.Helper()
		out := ansi.Strip(m.View().Content)
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("%q is missing in:\n%s", w, out)
			}
		}
	}
	shows("▌ Masters   ‹ 1 ›", "Workers     1", "ready to use", "2 VMs · 4 GB of memory of 16")
	press(tea.KeyLeft)
	shows("‹ 1 ›")
	// Only an odd number of masters.
	press(tea.KeyRight)
	shows("‹ 3 ›", "5 VMs, with a load balancer for the API · 9 GB")
	press(tea.KeyRight, tea.KeyRight)
	shows("‹ 5 ›", "This can be too much")
	press(tea.KeyLeft, tea.KeyLeft, tea.KeyDown, tea.KeyLeft, tea.KeyLeft)
	shows("Masters     1", "▌ Workers   ‹ 0 ›", "1 VM · 2 GB")
	// The tools need a cluster.
	press(tea.KeyDown, tea.KeyDown)
	shows("▌ Version   ‹ " + lab.K8sMinor + " ›")
	press(tea.KeyLeft, tea.KeyLeft, tea.KeyLeft)
	shows("‹ " + lab.Versions[2] + " ›")
	press(tea.KeyRight)
	if got := m.(openModel).open.Version; got != lab.Versions[1] {
		t.Errorf("the version is %q", got)
	}
	press(tea.KeyDown, tea.KeyRight)
	shows("▌ Tools     ‹ CKA, CKAD ›", "Helm, metrics-server")
	press(tea.KeyRight, tea.KeyRight)
	shows("‹ CKNE ›", "Cilium, Gateway API, Istio")
	// The own choice starts with them. Traefik brings the Gateway API, and goes with it.
	own := m.(openModel)
	own.set = len(lab.Toolsets) // the last exam, with the tools of the CKNE
	m = own
	press(tea.KeyRight, tea.KeyDown)
	shows("Tools       my own", "▌ ● Cilium", "○ Helm", "● Istio", "space mark")
	press(tea.KeySpace, tea.KeyRight, tea.KeySpace)
	shows("○ Cilium", "▌ ● Helm")
	press(tea.KeyDown, tea.KeySpace, tea.KeyRight, tea.KeySpace)
	shows("● Gateway API", "▌ ● Traefik")
	if got := m.(openModel).open.Tools; got != "helm,gateway-api,traefik,istio" {
		t.Errorf("the own tools are %q", got)
	}
	press(tea.KeyLeft, tea.KeySpace)
	if got := m.(openModel).open.Tools; got != "helm,istio" {
		t.Errorf("without the Gateway API: %q", got)
	}
	press(tea.KeyUp, tea.KeyUp, tea.KeyUp, tea.KeyUp, tea.KeyRight)
	shows("▌ Cluster   ‹ none, I create it ›", "Version     none", "Tools       none", "They need a cluster")
	press(tea.KeyDown, tea.KeyRight, tea.KeyDown, tea.KeyRight)
	shows("▌ Tools     ‹ none ›")
	if cmd := press(tea.KeyEnter); cmd == nil || !m.(openModel).chosen || m.(openModel).open != (state.Open{Masters: 1, Empty: true}) {
		t.Errorf("enter chooses %+v", m)
	}
	if cmd := press(tea.KeyEscape); cmd == nil {
		t.Error("esc does not close the form")
	}
}

func TestOpenReport(t *testing.T) {
	out := ansi.Strip(OpenReport(&state.Open{Masters: 3, Workers: 1}))
	for _, w := range []string{"open-lb    10.110.0.20", "open-cp3   10.110.0.23  control plane", "open-w1    10.110.0.31  worker", "seatrials ssh open-cp1"} {
		if !strings.Contains(out, w) {
			t.Errorf("%q is missing in:\n%s", w, out)
		}
	}
	if strings.Contains(out, "Created with") {
		t.Errorf("the usual version is not news:\n%s", out)
	}
	if out := ansi.Strip(OpenReport(&state.Open{Masters: 1, Version: lab.Versions[1]})); !strings.Contains(out, "Created with Kubernetes "+lab.Versions[1]) {
		t.Errorf("an older version says:\n%s", out)
	}
	if out := ansi.Strip(OpenReport(&state.Open{Masters: 1, Empty: true})); strings.Contains(out, "ready") || !strings.Contains(out, "without Kubernetes") {
		t.Errorf("an empty lab says:\n%s", out)
	}
}
