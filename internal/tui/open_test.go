package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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

func TestOpenResponsiveLayout(t *testing.T) {
	for _, theme := range themeIDs() {
		for _, size := range [][2]int{{40, 10}, {60, 14}, {90, 24}, {110, 24}, {150, 40}} {
			m := newOpenModel(state.Open{Masters: 3, Workers: 2}, 16)
			m.width, m.height, m.appearance, m.dark = size[0], size[1], theme, theme.dark(true)
			for _, own := range []bool{false, true} {
				if own {
					m.set = len(lab.Toolsets) + 1
				}
				for field := lineMasters; field <= lineOwn; field++ {
					if field == lineOwn && !own {
						continue
					}
					m.line = field
					if field == lineOwn {
						m.tool = len(lab.Tools) - 1
					}
					m.layout()
					view := m.View()
					text := ansi.Strip(view.Content)
					if !view.AltScreen || lipgloss.Height(text) != size[1] {
						t.Errorf("%s %v field %d: wrong screen height", theme, size, field)
					}
					for _, line := range strings.Split(text, "\n") {
						if lipgloss.Width(line) > size[0] {
							t.Errorf("%s %v: overflow %q", theme, size, line)
						}
					}
					if !strings.Contains(text, "▌") {
						t.Errorf("%s %v: selected field hidden", theme, size)
					}
					if size[0] >= 110 && !strings.Contains(text, "CONFIGURATION SUMMARY") {
						t.Fatal("summary missing")
					}
					for _, want := range []string{"enter create", "q close"} {
						if !strings.Contains(text, want) {
							t.Errorf("%v: action %q hidden", size, want)
						}
					}
				}
			}
			// Vertical movement follows the columns actually drawn at this width.
			m.line, m.tool = lineOwn, 0
			next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
			if next.(openModel).tool != m.columns() {
				t.Fatal("navigation differs from rendered tool grid")
			}
			before := m.open
			m.line = lineMasters
			m.layout()
			next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
			if next.(openModel).open != before || next.(openModel).chosen {
				t.Fatal("scrolling submits or edits configuration")
			}
		}
	}
}

func TestOpenTexts(t *testing.T) {
	m := newOpenModel(state.Open{Masters: 1, Workers: 1}, 32)
	for _, width := range []int{70, 124} {
		m.width, m.height = width, 30
		m.layout()
		text, _ := m.form()
		for _, line := range strings.Split(ansi.Strip(text), "\n") {
			if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "  ") {
				t.Errorf("%d: %q has no margin", width, line)
			}
		}
	}
	if out := ansi.Strip(m.summary()); !strings.Contains(out, "1 control-plane · 1 worker ") || !strings.Contains(out, "none") {
		t.Errorf("summary:\n%s", out)
	}
}
