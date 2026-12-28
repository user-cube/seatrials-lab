package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/progress"
)

func TestLiveProgressDetails(t *testing.T) {
	now := time.Now()
	cancelled := 0
	m := &liveModel{title: "Prepare a lab", current: -1, start: now, now: now, width: 80, height: 24, cancel: func() { cancelled++ }}
	m.Update(planMsg{{ID: "vm", Title: "Create machines", Estimate: time.Minute}, {ID: "ready", Title: "Wait for cluster", Estimate: time.Minute}})
	m.Update(beginMsg("vm"))
	m.Update(detailMsg("lab-cp"))
	m.Update(detailMsg("lab-cp"))
	if len(m.history) != 2 {
		t.Fatal("repeated detail events should be deduplicated")
	}
	m.Update(countMsg{1, 2})
	out := ansi.Strip(m.View().Content)
	for _, want := range []string{"Elapsed", "step 1 of 2", "Now: lab-cp", "1/2", "d details", "Ctrl+C stop"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Recent progress") {
		t.Fatal("details should be collapsed initially")
	}
	m.Update(tea.KeyPressMsg{Code: 'd'})
	if !strings.Contains(ansi.Strip(m.View().Content), "Recent progress (not shell logs)") {
		t.Fatal("details did not open")
	}
	for i := range 20 {
		m.Update(detailMsg(fmt.Sprintf("node-%d", i)))
	}
	if len(m.history) != 8 {
		t.Fatal("history is not bounded")
	}
	m.now = m.begun.Add(2 * time.Minute)
	if !strings.Contains(ansi.Strip(m.View().Content), "Taking longer than estimated") {
		t.Fatal("missing slow-step explanation")
	}
	m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cancelled != 1 || !m.stopping {
		t.Fatal("cancellation must be requested once")
	}
	_, cmd := m.Update(doneMsg{context.Canceled})
	if !quits(cmd) {
		t.Fatal("completion should not wait for a keypress")
	}
	out = ansi.Strip(m.View().Content)
	if !strings.Contains(out, "Operation stopped") || strings.Contains(out, "100%") {
		t.Fatal("stopped operation reported as successful")
	}
}

// The work leaves nothing in the terminal, unless it fails. The terminal clears
// the last line at the end, so that can not be the bar.
func TestLiveProgressAtTheEnd(t *testing.T) {
	for _, err := range []error{nil, errors.New("no space")} {
		m := &liveModel{title: "Prepare a lab", current: -1, start: time.Now(), now: time.Now(), width: 80, height: 24}
		m.Update(planMsg{{ID: "vm", Title: "Create machines", Estimate: time.Minute}})
		m.Update(beginMsg("vm"))
		if !m.View().AltScreen {
			t.Error("the work does not have its own screen")
		}
		m.Update(doneMsg{err})
		v := m.View()
		out := ansi.Strip(v.Content)
		if v.AltScreen {
			t.Error("the last view must go to the terminal")
		}
		if err == nil && out != "" {
			t.Errorf("the work leaves text:\n%s", out)
		}
		if err != nil && (!strings.HasSuffix(out, "\n") || !strings.Contains(out, "Create machines") || !strings.Contains(out, "no space") || !strings.Contains(out, "%")) {
			t.Errorf("the failure is lost at the end:\n%q", out)
		}
	}
}

// A short check does not open a screen.
func TestBriefWork(t *testing.T) {
	m := &liveModel{title: "Checking", brief: true, start: time.Now(), now: time.Now(), width: 80, height: 24, current: -1}
	if v := m.View(); v.AltScreen || v.Content != "" {
		t.Error("the screen opens at once")
	}
	m.now = m.start.Add(time.Second)
	if v := m.View(); !v.AltScreen || !strings.Contains(v.Content, "Checking") {
		t.Error("the screen does not open for a long check")
	}
}

func TestLiveProgressRendering(t *testing.T) {
	for _, size := range [][2]int{{40, 14}, {60, 20}, {100, 30}} {
		for _, failure := range []bool{false, true} {
			m := &liveModel{title: "Prepare environment", current: -1, start: time.Now(), now: time.Now(), width: size[0], height: size[1]}
			var steps planMsg
			for i := range 30 {
				steps = append(steps, progress.Step{ID: fmt.Sprint(i), Title: fmt.Sprintf("Step %d with a long description that must stay inside the screen", i), Estimate: time.Second})
			}
			m.Update(steps)
			m.Update(beginMsg("15"))
			m.Update(detailMsg("\x1b[31mnode\x1b[0m\nready\r\a"))
			if m.detail != "node ready" {
				t.Fatalf("unsafe detail: %q", m.detail)
			}
			m.details = true
			if failure {
				m.Update(doneMsg{errors.New("provisioning failed")})
			}
			view := m.View()
			if view.AltScreen == failure {
				t.Fatal("only a failure stays in the terminal")
			}
			out := ansi.Strip(view.Content)
			if lipgloss.Height(out) > size[1] {
				t.Errorf("%v: output exceeds screen height", size)
			}
			for _, line := range strings.Split(out, "\n") {
				if lipgloss.Width(line) > size[0] {
					t.Errorf("%v: line overflows", size)
				}
			}
			if !strings.Contains(out, "Step 15") {
				t.Fatal("active step hidden")
			}
			if failure && !strings.Contains(out, "provisioning failed") {
				t.Fatal("failure reason hidden")
			}
		}
	}
	m := &liveModel{brief: true, ended: true}
	if m.View().Content != "" {
		t.Fatal("brief success should disappear")
	}
	m.err = errors.New("failed")
	if m.View().Content == "" {
		t.Fatal("brief failure should remain visible")
	}
	// A zero-duration estimate cannot make a running or failed operation
	// claim 100%; only successful completion can do that.
	m = &liveModel{width: 80, current: 0, steps: []progress.Step{{ID: "x", Title: "Work"}}, now: time.Now()}
	if strings.Contains(ansi.Strip(m.bar()), "100%") {
		t.Fatal("running operation claims completion")
	}
	m.ended = true
	if !strings.Contains(ansi.Strip(m.bar()), "100%") {
		t.Fatal("success does not reach completion")
	}
}
