package tui

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/user-cube/seatrials-lab/internal/progress"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

func TestLoad(t *testing.T) {
	for _, port := range []bool{true, false} {
		for _, width := range []int{36, 60, 80, 124, 200} {
			for _, rows := range []int{2, 3, 4} {
				for count := 0; count <= 60; count++ {
					c := load(count, rows, width, port)
					if c.trip(width, port) < leastTrip || c.rows > rows || c.count < 1 || c.count > c.columns*c.rows || c.count <= c.columns*(c.rows-1) {
						t.Fatalf("%d in %d, %d rows, port %v: %+v", count, width, rows, port, c)
					}
					if c.count > 12 || c.rows > 2 || c.columns > 6 {
						t.Fatal("visual cargo exceeded its cap")
					}
					if width >= 80 && count > 0 && count <= 12 && c.count != count {
						t.Errorf("%d in %d: only %d containers", count, width, c.count)
					}
					// No container is over another one, and equal colours do not touch.
					for _, place := range []func(int) (float64, float64){c.onShip, func(i int) (float64, float64) { return c.onLand(c.count - 1 - i) }} {
						used := map[[2]float64]int{}
						for i := range c.count {
							x, y := place(i)
							if _, taken := used[[2]float64{x, y}]; taken || y < 0 || y >= float64(c.rows) {
								t.Fatalf("%+v: container %d has a bad place", c, i)
							}
							used[[2]float64{x, y}] = i
						}
						for at, i := range used {
							for _, next := range [][2]float64{{at[0] + containerWidth, at[1]}, {at[0], at[1] + 1}} {
								if j, ok := used[next]; ok && c.colour(i) == c.colour(j) {
									t.Errorf("%+v: %d and %d have the same colour", c, i, j)
								}
							}
						}
					}
				}
			}
		}
	}
}

func rowsFit(t *testing.T, rows []string, height, width int) {
	t.Helper()
	if len(rows) != height {
		t.Fatalf("%d rows, want %d", len(rows), height)
	}
	for _, row := range rows {
		if lipgloss.Width(row) != width {
			t.Fatalf("a row of %d columns, want %d", lipgloss.Width(row), width)
		}
	}
}

func TestSail(t *testing.T) {
	for _, width := range []int{30, 80} {
		c := load(5, 2, width, false)
		seen := map[string]bool{}
		for i := range 101 {
			rows := sail(c, float64(i)/100, width, 7, cyan)
			rowsFit(t, rows, c.rows+shipRows, width)
			seen[rows[2]] = true
		}
		// One rigid sprite per terminal column; no fractional edge frames.
		if want := c.trip(width, false) + 1; len(seen) != want {
			t.Errorf("%d: the ship has %d places, want %d", width, len(seen), want)
		}
		base := sail(c, 0, width, 7, cyan)
		for i := range 101 {
			fraction := float64(i) / 100
			at := int(math.Round(fraction * float64(c.trip(width, false))))
			rows := sail(c, fraction, width, 7, cyan)
			for y := 0; y < c.rows+shipRows-1; y++ {
				initial := []rune(ansi.Strip(base[y]))[:c.ship()]
				moved := []rune(ansi.Strip(rows[y]))[at : at+c.ship()]
				if string(initial) != string(moved) {
					t.Fatalf("ship deforms at progress %v row %d", fraction, y)
				}
			}
		}
		hull := func(fraction float64) string { return ansi.Strip(sail(c, fraction, width, 0, cyan)[2]) }
		if !strings.HasPrefix(hull(0), "█") || !strings.HasPrefix(hull(-1), "█") || !strings.HasSuffix(hull(1), "█  ") || !strings.HasSuffix(hull(2), "█  ") {
			t.Errorf("%d: the ship does not go from the start to the flag", width)
		}
	}
}

func TestGlide(t *testing.T) {
	for _, trip := range []int{leastTrip, 90} {
		shown, frames := 0.0, 0
		for ; shown != 1 && frames < 1000; frames++ {
			next := glide(shown, 1, trip)
			if next <= shown || (next-shown)*float64(trip) > 0.5 {
				t.Fatalf("%d: from %v to %v", trip, shown, next)
			}
			shown = next
		}
		if frames > 320 {
			t.Errorf("%d: %d frames for all the trip", trip, frames)
		}
	}
	if glide(0.6, 0.5, 90) != 0.6 {
		t.Error("the ship goes back")
	}
}

func TestDock(t *testing.T) {
	for _, width := range []int{48, 80, 124} {
		for _, count := range []int{1, 6, 11, 13, 24, 30, 60, 150} {
			c := load(count, 3, width, true)
			for i := range 201 {
				fraction, landed := min(1, float64(i)/100), max(0, float64(i-100)/100*float64(c.count))
				rows := dock(c, fraction, landed, width, i, cyan)
				rowsFit(t, rows, craneRows+c.rows+shipRows, width)
				for _, row := range rows[:len(rows)-1] {
					if strings.ContainsAny(ansi.Strip(row), "▏▎▍▌▋▊▉▁▂▃▄▅▆▇") {
						t.Fatal("moving cargo or crane contains fractional pixels")
					}
				}
			}
			// The deck is empty at the end, and all the containers are on land.
			solid := func(landed float64, from, to int) (cells int) {
				top := craneRows
				if from >= width-c.quay()+1 {
					top -= quayRise
				}
				for _, row := range dock(c, 1, landed, width, 0, cyan)[top : top+c.rows] {
					// Every container remains three occupied cells wide.
					for _, r := range []rune(ansi.Strip(row))[from:to] {
						if r != ' ' {
							cells++
						}
					}
				}
				return cells
			}
			quay := width - c.quay()
			deck := [2]int{quay - 1 - c.ship() + deckStart, quay - 1}
			all := c.count * containerWidth
			if solid(0, deck[0], deck[1]) != all || solid(0, quay+1, width) != 0 ||
				solid(float64(c.count), deck[0], deck[1]) != 0 || solid(float64(c.count), quay+1, width) != all {
				t.Errorf("%d of %d: the containers are not all on the ship first, and on land at the end", count, width)
			}
		}
	}
}

func TestSeaDesignMotion(t *testing.T) {
	for _, width := range []int{30, 60, 124} {
		for frame := range 100 {
			for _, r := range swell(width, frame) {
				if !strings.ContainsRune("▁▂▃▄", r) {
					t.Fatal("water should stay below half a cell")
				}
			}
		}
	}
	if ease(-1) != 0 || ease(0) != 0 || ease(1) != 1 || ease(2) != 1 {
		t.Fatal("easing endpoints changed")
	}
	if ease(0.1) >= 0.1 || ease(0.9) <= 0.9 {
		t.Fatal("crane should slow down near pickup/release")
	}
	for i := range 100 {
		if ease(float64(i)/100) > ease(float64(i+1)/100) {
			t.Fatal("crane moves backwards")
		}
	}
}

// The ship waits in the port for the containers of the cluster, one for each.
func TestMoveInThePort(t *testing.T) {
	m := &liveModel{width: 124, height: 40, steps: []progress.Step{
		{ID: "settle", Estimate: time.Minute, Containers: true}, {ID: "start", Estimate: time.Minute},
		{ID: "wait", Estimate: time.Minute, Containers: true, Expected: 9}, {ID: "setup", Estimate: time.Minute}}}
	run := func() {
		for range 1500 {
			m.percent()
			m.move()
		}
	}
	m.Update(countMsg{6, 14})
	if run(); m.shown >= 1 || m.landed != 0 || m.cargo(3).count != 9 {
		t.Errorf("in the first wait: ship %v, landed %v, %+v", m.shown, m.landed, m.cargo(3))
	}
	m.current = 2
	for _, x := range []countMsg{{0, 11}, {6, 11}, {5, 12}, {11, 12}, {12, 12}} {
		m.Update(x)
		want := max(float64(x.done), m.landed)
		if run(); m.shown != 1 || m.landed != want || m.cargo(3).count != x.total {
			t.Errorf("%+v: ship %v, landed %v, %+v", x, m.shown, m.landed, m.cargo(3))
		}
	}
	m.landed, m.current, m.done, m.total = 3, 3, 0, 0
	if run(); m.landed != 12 {
		t.Errorf("after the wait: landed %v", m.landed)
	}
}

func TestCraneReturnsBeforeNextPickup(t *testing.T) {
	m := &liveModel{width: 80, height: 24, shown: 1, loaded: 6, total: 6, done: 1,
		steps: []progress.Step{{ID: "wait", Estimate: time.Minute, Containers: true, Expected: 6}}}
	for range 100 {
		m.move()
	}
	if m.landed != 1 || m.returnFrame != 24 {
		t.Fatalf("hook should return even with no next ready container: landed %v, return %d", m.landed, m.returnFrame)
	}
	c := m.cargo(m.deckRows())
	seen := map[string]bool{}
	for frame := 1; frame <= 24; frame++ {
		rows := dockReturning(c, 1, 1, 80, 0, cyan, float64(frame)/24)
		rowsFit(t, rows, craneRows+c.rows+shipRows, 80)
		seen[ansi.Strip(rows[0])] = true
	}
	if len(seen) < 3 {
		t.Fatal("empty trolley does not travel back towards the ship")
	}
	m.done = 2
	m.move()
	if m.returnFrame != 0 || m.landed <= 1 {
		t.Fatal("next pickup did not resume after return")
	}
	m.Update(planMsg{{ID: "new", Estimate: time.Minute}})
	if m.returnFrame != 0 || m.landed != 0 {
		t.Fatal("new plan kept old crane state")
	}
}

func TestTallCraneAndGroupedCargo(t *testing.T) {
	for _, count := range []int{13, 24, 60, 150} {
		c := load(count, 4, 124, true)
		// The highest landed container remains below the raised hook path.
		_, top := c.onLand((c.rows - 1) * c.columns)
		if top+craneRows-quayRise <= 1 {
			t.Fatal("stack reaches the crane's transfer lane")
		}
		rows := dock(c, 1, float64(c.count), 124, 0, cyan)
		rowsFit(t, rows, craneRows+c.rows+shipRows, 124)
	}
	m := &liveModel{width: 60, height: 40, start: time.Now().Add(-time.Minute), now: time.Now(), loaded: 150,
		steps: []progress.Step{{ID: "wait", Containers: true, Expected: 11, Estimate: time.Minute}}}
	if m.containerCount() != 150 {
		t.Fatal("visual capacity changed actual container count")
	}
	if out := ansi.Strip(strings.Join(m.trip(20), "\n")); !strings.Contains(out, "represent 150 containers") {
		t.Fatalf("grouped markers are not explained:\n%s", out)
	}
}

func TestVisualCargoCapAndStableGeometry(t *testing.T) {
	for _, width := range []int{36, 60, 80, 124, 200} {
		m := &liveModel{width: width, height: 40, shown: 1, steps: []progress.Step{{ID: "wait", Containers: true, Estimate: time.Minute}}}
		initial := m.cargo(2)
		for _, count := range []int{1, 11, 12, 13, 52, 150, 1000} {
			m.loaded = count
			c := m.cargo(2)
			if c.count > maxVisualContainers || c.columns > 6 || c.rows != 2 {
				t.Fatalf("invalid visual load: %+v", c)
			}
			if c.ship() != initial.ship() || c.quay() != initial.quay() || c.trip(width, true) != initial.trip(width, true) {
				t.Fatal("cluster count resized the scene")
			}
		}
		m.loaded, m.done, m.total = 52, 26, 52
		for range 1500 {
			m.move()
		}
		if m.landed != float64(m.cargo(2).count/2) {
			t.Fatal("visual delivery does not match real progress")
		}
		if m.done != 26 || m.total != 52 {
			t.Fatal("visual grouping changed real counts")
		}
	}
}

func TestSeaLine(t *testing.T) {
	for size, want := range map[[2]int]string{{80, 24}: "▁▂▃▂", {50, 24}: "────", {80, 12}: "────"} {
		line := ansi.Strip(seaLine(size[0], size[1], cyan))
		if !strings.HasPrefix(line, want) || lipgloss.Width(line) != size[0] {
			t.Errorf("%v: %q", size, line)
		}
	}
}

// The ship and the port are in the screens that have space, with all the steps
// in view, and the screen is always full.
func TestLiveShip(t *testing.T) {
	now := time.Now()
	steps := []progress.Step{{ID: "a", Title: "Create machines", Estimate: time.Second}, {ID: "b", Title: "Start the VMs", Estimate: time.Minute},
		{ID: "c", Title: "Start cluster", Estimate: time.Minute, Containers: true}, {ID: "d", Title: "Prepare the task", Estimate: time.Minute}}
	for size, want := range map[[2]int]string{{200, 60}: "port", {124, 32}: "port", {80, 24}: "port", {80, 20}: "flag", {40, 24}: "port", {80, 14}: "bar", {30, 10}: "bar"} {
		for _, details := range []bool{false, true} {
			m := &liveModel{title: "Prepare a lab", start: now.Add(-time.Minute), begun: now.Add(-30 * time.Second), now: now, steps: steps,
				width: size[0], height: size[1], details: details, detail: "lab-cp", history: []string{"1", "2", "3", "4", "5"}}
			out := ansi.Strip(m.View().Content)
			lines := strings.Split(out, "\n")
			if len(lines) != size[1] || lipgloss.Width(out) > size[0] {
				t.Errorf("%v: %d lines, %d columns", size, len(lines), lipgloss.Width(out))
			}
			if !strings.Contains(out, "Create machines") || !strings.Contains(out, "%") || !strings.Contains(lines[len(lines)-1], "Ctrl+C") {
				t.Errorf("%v details %v: something is missing\n%s", size, details, out)
			}
			got := "bar"
			if strings.Contains(out, "⚑") {
				got = "flag"
			} else if strings.Contains(out, "████████") {
				got = "port"
			}
			if !details && got != want {
				t.Errorf("%v: %s, want %s\n%s", size, got, want, out)
			}
		}
	}
}

func TestCheckShip(t *testing.T) {
	task := &task.Task{ID: "one", Title: "One", Minutes: 10, Checks: make([]task.Check, 4)}
	for _, width := range []int{40, 80, 124} {
		m := model{task: task, attempt: &state.Attempt{ID: "one", StartedAt: time.Now()}, checking: true, done: 2, total: 4, tab: tabChecks}
		next, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 30})
		before := next.View().Content
		if out := ansi.Strip(before); !strings.Contains(out, "⚑") || !strings.Contains(out, "Checking your work · 2 of 4") {
			t.Errorf("%d: no ship\n%s", width, out)
		}
		for range 3 {
			next, _ = next.Update(frameMsg{})
		}
		if next.View().Content == before {
			t.Errorf("%d: the waves do not move", width)
		}
		next, _ = next.Update(doneMsg{err: errors.New("no")})
		if out := ansi.Strip(next.View().Content); strings.Contains(out, "⚑") {
			t.Errorf("%d: the ship stays after the check\n%s", width, out)
		}
	}
}

// A cluster that gets ready all at once does not leave the crane far behind.
func TestCraneKeepsUp(t *testing.T) {
	m := &liveModel{width: 100, height: 36, shown: 1, loaded: 11, total: 11, done: 11, current: 1,
		steps: []progress.Step{{ID: "wait", Containers: true, Estimate: time.Minute}, {ID: "task", Estimate: time.Minute}}}
	frames := 0
	for ; int(m.landed) < 11 && frames < 1000; frames++ {
		m.move()
	}
	if frames > 140 { // 7 seconds
		t.Errorf("the crane needs %d frames for 11 containers", frames)
	}
}

func TestBoomStaysInOnePiece(t *testing.T) {
	c := load(11, 2, 100, true)
	for i := range 100 {
		for _, rows := range [][]string{
			dock(c, 1, float64(i)/100*float64(c.count), 100, 0, cyan),
			dockReturning(c, 1, 3, 100, 0, cyan, float64(i+1)/100),
		} {
			if boom := ansi.Strip(rows[0]); strings.Contains(boom, "┘") {
				t.Fatalf("the hook is on the boom: %q", boom)
			}
			if strings.Contains(ansi.Strip(rows[0]), "╤") && !strings.Contains(rows[0], "48;2;214;163;76") {
				t.Fatalf("the trolley cuts the boom: %q", rows[0])
			}
		}
	}
}

func TestGroupedCargoNoteFits(t *testing.T) {
	for width := 30; width <= 110; width++ {
		m := &liveModel{width: width, height: 36, shown: 1, loaded: 150, total: 150, done: 80, now: time.Now(), start: time.Now().Add(-20 * time.Second),
			steps: []progress.Step{{ID: "wait", Containers: true, Estimate: time.Minute}, {ID: "task", Estimate: time.Minute}}}
		for _, row := range m.trip(20) {
			if ansi.StringWidth(row) > width {
				t.Errorf("%d: %q is too wide", width, ansi.Strip(row))
			}
		}
	}
}
