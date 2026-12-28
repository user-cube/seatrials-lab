package tui

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/tasks"
)

func TestViewFollowsTheStateFile(t *testing.T) {
	store := state.Store{Dir: t.TempDir()}
	x := &task.Task{ID: "demo", Title: "Demo task", Domain: "Storage", Minutes: 10, Statement: "Do the thing.",
		Checks: []task.Check{{Name: "It works", Points: 5}}}
	m := model{store: store, style: "notty", now: time.Now(),
		find: func(*state.Attempt) (*task.Task, error) { return x, nil }}
	m.load()
	screen := func(msg tea.Msg) string {
		next, _ := m.Update(msg)
		m = next.(model)
		return ansi.Strip(m.View().Content)
	}

	if s := screen(tea.WindowSizeMsg{Width: 60, Height: 24}); !strings.Contains(s, "No task in progress") {
		t.Errorf("no task:\n%s", s)
	}

	start := time.Now()
	attempt := &state.Attempt{ID: "demo", StartedAt: start}
	save := func() {
		if err := store.Save(&state.State{Task: attempt}); err != nil {
			t.Fatal(err)
		}
	}
	save()
	s := screen(tick(start.Add(65 * time.Second)))
	for _, want := range []string{"Demo task", "Do the thing.", "01:05 / 10:00", "none run yet", "IN PROGRESS"} {
		if !strings.Contains(s, want) {
			t.Errorf("%q is missing in:\n%s", want, s)
		}
	}
	if strings.Contains(s, "It works") {
		t.Error("the checks show before the first check")
	}

	attempt.Record([]state.Result{{Name: "It works", Points: 5, Expected: "yes", Found: "no"}}, start.Add(2*time.Minute))
	save()
	s = screen(tick(start.Add(3 * time.Minute)))
	for _, want := range []string{"0 of 5 points", "✗ It works", "expected yes", "found    no", "NOT YET", "0 of 1 checks passed"} {
		if !strings.Contains(s, want) {
			t.Errorf("%q is missing in:\n%s", want, s)
		}
	}
	for _, line := range strings.Split(s, "\n") {
		if lipgloss.Width(line) > 60 {
			t.Errorf("the line is wider than the terminal: %q", line)
		}
	}
	if n := lipgloss.Height(s); n != 24 {
		t.Errorf("the view has %d lines, the terminal has 24", n)
	}
}

func TestBarIsFullOnlyAtTheEnd(t *testing.T) {
	for fraction, want := range map[float64]string{
		0: "░░░░", 0.01: "█░░░", 0.5: "██░░", 0.99: "███░", 1: "████", 3: "████",
	} {
		if got := ansi.Strip(Bar(fraction, 4, green)); got != want {
			t.Errorf("%v: got %s, want %s", fraction, got, want)
		}
	}
}

func TestListShowsTheBestResults(t *testing.T) {
	one := &task.Exam{ID: "one", Name: "ONE", Title: "First exam", Domains: map[string]int{"Storage": 100}}
	two := &task.Exam{ID: "two", Name: "TWO", Title: "Second exam", Domains: map[string]int{"Storage": 40}}
	all := []*task.Task{
		{ID: "a", Exam: one, Title: "A", Domain: "Storage", Minutes: 5},
		{ID: "b", Exam: one, Title: "B", Domain: "Storage", Minutes: 5},
		{ID: "c", Exam: one, Title: "C", Domain: "Storage", Minutes: 5},
	}
	out := ansi.Strip(List(all, map[string]state.Best{
		"a": {Points: 8, Total: 8, Seconds: 300}, "b": {Points: 2, Total: 8},
	}))
	for _, want := range []string{" 33%  1 of 3 tasks solved", "solved in 05:00", "best 25%", "○ c   5 min  C\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "First exam") {
		t.Errorf("the exam shows, but there is only one:\n%s", out)
	}
	out = ansi.Strip(List(append(all, &task.Task{ID: "d", Exam: two, Title: "D", Domain: "Storage", Minutes: 5}), nil))
	for _, want := range []string{"First exam", "Storage 100% of the exam", "Second exam", "Storage 40% of the exam"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing in:\n%s", want, out)
		}
	}
}

func TestExperimentalExams(t *testing.T) {
	ready := &task.Exam{ID: "one", Name: "ONE", Title: "First exam", Domains: map[string]int{"Storage": 100}}
	early := &task.Exam{ID: "two", Name: "TWO", Title: "Second exam", Domains: map[string]int{"Storage": 100}, Experimental: true}
	a, b := &task.Task{ID: "a", Exam: ready, Domain: "Storage"}, &task.Task{ID: "b", Exam: early, Domain: "Storage"}
	if out := List([]*task.Task{a}, nil); strings.Contains(out, "experimental") {
		t.Errorf("the list of an exam that is not experimental says that it is:\n%s", out)
	}
	for _, some := range [][]*task.Task{{b}, {a, b}} {
		out := ansi.Strip(List(some, nil))
		if strings.Count(out, "Second exam · experimental") != 1 || strings.Count(out, experimental) != 1 || strings.Contains(out, "First exam · experimental") {
			t.Errorf("the list must mark only the second exam, with one warning:\n%s", out)
		}
	}
	if out := ansi.Strip(ExamIntro(early, &state.Exam{}, nil)); !strings.Contains(out, experimental) {
		t.Errorf("the mock exam does not warn:\n%s", out)
	}
}

func TestListCountsASharedTaskOnce(t *testing.T) {
	one := &task.Exam{ID: "one", Name: "ONE", Title: "First exam", Domains: map[string]int{"Storage": 100}}
	two := &task.Exam{ID: "two", Name: "TWO", Title: "Second exam", Domains: map[string]int{"Networking": 100}}
	out := ansi.Strip(List([]*task.Task{
		{ID: "a", Exam: one, Title: "A", Domain: "Storage"},
		{ID: "b", Exam: one, Title: "B", Domain: "Storage"},
		{ID: "a", Exam: two, Title: "A", Domain: "Networking", Shared: true},
	}, map[string]state.Best{"a": {Points: 8, Total: 8, Seconds: 300}}))
	if !strings.Contains(out, "50%  1 of 2 tasks solved") || strings.Count(out, "solved in 05:00") != 2 {
		t.Errorf("want 1 of 2 tasks solved, and the result in both exams:\n%s", out)
	}
}

func TestCheckInsideTheView(t *testing.T) {
	store := state.Store{Dir: t.TempDir()}
	x := &task.Task{ID: "demo", Title: "Demo task", Domain: "Storage", Minutes: 10, Statement: "Do it.",
		Checks: []task.Check{{Name: "It works", Points: 5}, {Name: "It lasts", Points: 5}}}
	attempt := &state.Attempt{ID: "demo", StartedAt: time.Now()}
	if err := store.Save(&state.State{Task: attempt}); err != nil {
		t.Fatal(err)
	}
	runs := 0
	m := model{store: store, style: "notty", now: time.Now(), check: func() { runs++ },
		find: func(*state.Attempt) (*task.Task, error) { return x, nil }}
	m.load()
	screen := func(msg tea.Msg) string {
		next, _ := m.Update(msg)
		m = next.(model)
		return ansi.Strip(m.View().Content)
	}
	expect := func(s string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(s, want) {
				t.Errorf("%q is missing in:\n%s", want, s)
			}
		}
	}
	press := tea.KeyPressMsg{Code: 'c', Text: "c"}

	screen(tea.WindowSizeMsg{Width: 80, Height: 30})
	expect(screen(press), "CHECKING", "0 of 2 checks")
	screen(press)
	if runs != 1 {
		t.Errorf("the check ran %d times, want 1", runs)
	}
	expect(screen(countMsg{1, 2}), "50%", "1 of 2 checks")

	expect(screen(doneMsg{errors.New("the lab is busy")}), "The check did not run", "the lab is busy", "IN PROGRESS")

	screen(press)
	attempt.Record([]state.Result{{Name: "It works", Points: 5, Passed: true}, {Name: "It lasts", Points: 5, Passed: true}}, time.Now())
	if err := store.Save(&state.State{Task: attempt}); err != nil {
		t.Fatal(err)
	}
	s := screen(doneMsg{})
	expect(s, "SOLVED", "100%", "Task solved")
	if strings.Contains(s, "did not run") {
		t.Error("the old error is still there")
	}
}

func TestSolutionInsideTheView(t *testing.T) {
	store := state.Store{Dir: t.TempDir()}
	x := &task.Task{ID: "demo", Title: "Demo task", Domain: "Storage", Minutes: 10, Statement: "Do it.",
		Explanation: "Turn it on.", Checks: []task.Check{{Name: "It works", Points: 5}}}
	attempt := &state.Attempt{ID: "demo", StartedAt: time.Now()}
	save := func() {
		if err := store.Save(&state.State{Task: attempt}); err != nil {
			t.Fatal(err)
		}
	}
	save()
	m := model{store: store, style: "notty", now: time.Now(), check: func() {},
		find: func(*state.Attempt) (*task.Task, error) { return x, nil }}
	m.load()
	send := func(msg tea.Msg) string {
		next, _ := m.Update(msg)
		m = next.(model)
		return ansi.Strip(m.View().Content)
	}
	press := func(key rune) string { return send(tea.KeyPressMsg{Code: key, Text: string(key)}) }
	expect := func(step, s string, solution bool) {
		t.Helper()
		if got := strings.Contains(s, "Turn it on."); got != solution {
			t.Errorf("%s: solution on the screen is %v, want %v:\n%s", step, got, solution, s)
		}
	}

	send(tea.WindowSizeMsg{Width: 80, Height: 30})
	s := press('s')
	expect("before a check, asking", s, false)
	if !strings.Contains(s, "Show the first step?") || !strings.Contains(s, "You have not checked your work yet") {
		t.Errorf("no question before a check:\n%s", s)
	}
	expect("before a check, no", press('n'), false)
	press('s')
	expect("before a check, yes", press('y'), true)
	press('s')
	m.revealed = false

	attempt.Record([]state.Result{{Name: "It works", Points: 5}}, time.Now())
	save()
	send(doneMsg{})
	s = press('s')
	expect("unsolved, asking", s, false)
	if !strings.Contains(s, "Show the first step?") || strings.Contains(s, "You have not checked") {
		t.Errorf("no question:\n%s", s)
	}
	expect("answer no", press('n'), false)
	expect("y without a question", press('y'), false)
	press('s')
	expect("answer yes", press('y'), true)
	expect("back to the task", press('s'), false)

	attempt.Record([]state.Result{{Name: "It works", Points: 5, Passed: true}}, time.Now())
	save()
	send(doneMsg{})
	expect("solved", press('s'), true)

	// A new attempt at the same task starts without the solution.
	attempt = &state.Attempt{ID: "demo", StartedAt: time.Now().Add(time.Hour)}
	save()
	expect("new attempt", send(tick(time.Now())), false)
}

func TestTabsAndTheNextTask(t *testing.T) {
	store := state.Store{Dir: t.TempDir()}
	exam := &task.Exam{Name: "ONE", Docs: []task.Doc{{Name: "Helm", URL: "https://helm.sh/docs/"}}}
	var all []*task.Task
	for _, id := range []string{"a", "b", "c"} {
		all = append(all, &task.Task{ID: id, Exam: exam, Title: "Task " + id, Domain: "Storage", Minutes: 7,
			Statement: strings.Repeat("Line.\n\n", 40), Explanation: "Turn it on.", Checks: []task.Check{{Name: "It works", Points: 5}}})
	}
	st := &state.State{Task: &state.Attempt{ID: "a", StartedAt: time.Now()}, Best: map[string]state.Best{"b": {Points: 5, Total: 5}}}
	save := func() {
		t.Helper()
		if err := store.Save(st); err != nil {
			t.Fatal(err)
		}
	}
	save()
	m := model{store: store, style: "notty", now: time.Now(), check: func() {}, back: true,
		find:     func(*state.Attempt) (*task.Task, error) { return all[0], nil },
		nextTask: func(st *state.State) *task.Task { return Next(all, st) }}
	m.load()
	var cmd tea.Cmd
	send := func(msg tea.Msg) string {
		var next tea.Model
		next, cmd = m.Update(msg)
		m = next.(model)
		return ansi.Strip(m.View().Content)
	}
	press := func(key rune) string { return send(tea.KeyPressMsg{Code: key, Text: string(key)}) }
	on := func(step string, tab int) {
		t.Helper()
		if m.tab != tab {
			t.Errorf("%s: tab %d is open, want %d", step, m.tab, tab)
		}
	}
	has := func(s string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(s, want) {
				t.Errorf("%q is missing in:\n%s", want, s)
			}
		}
	}
	send(tea.WindowSizeMsg{Width: 100, Height: 20})
	has(press('2'), "You have not checked your work yet")
	press('n')
	press('r')
	if m.asking != "" {
		t.Error("it offers the next task before this one is solved")
	}

	// Each tab stays where the user left it.
	press('1')
	press('G')
	end := m.body.YOffset()
	press('4')
	press('1')
	if end == 0 || m.body.YOffset() != end {
		t.Errorf("the task is at line %d, want %d", m.body.YOffset(), end)
	}

	// Tab goes past the solution while it is closed.
	st.Task.Record([]state.Result{{Name: "It works", Points: 5}}, time.Now())
	save()
	send(tick(time.Now()))
	on("a check from another terminal", tabChecks)
	send(tea.KeyPressMsg{Code: tea.KeyTab})
	on("tab", tabDocs)
	send(tea.KeyPressMsg{Code: tea.KeyLeft})
	on("left", tabChecks)
	press('3')
	press('y')
	on("yes to the solution", tabSolution)
	press('1')
	press('3')
	on("the second time", tabSolution)

	// The next task is the first one that is not solved.
	st.Task.Record([]state.Result{{Name: "It works", Points: 5, Passed: true}}, time.Now())
	st.Keep(st.Task)
	save()
	has(send(doneMsg{}), "2 Checks 1/1", "Next  Task c", "n next task", "r do it again", "q back")
	has(press('n'), "Start c?")
	if press('x'); m.action != "" || cmd != nil {
		t.Error("no starts the next task")
	}
	press('r')
	if press('y'); m.action != ViewAgain || cmd == nil {
		t.Errorf("the action is %q, want %q", m.action, ViewAgain)
	}
	press('n')
	if press('y'); m.action != ViewNext || cmd == nil || m.next != all[2] {
		t.Errorf("the action is %q with %v, want %q with c", m.action, m.next, ViewNext)
	}

	st.Best["c"] = state.Best{Points: 5, Total: 5}
	if next := Next(all, st); next != nil {
		t.Errorf("every task is solved, and the next one is %s", next.ID)
	}
}

func TestSolutionStepByStep(t *testing.T) {
	text := "# Title\n\nThe reason.\n\nRun every command on lab-cp.\n\n## 1. Look\n\n```bash\n## 9. not a title\n```\n\n## 2. Repair\n\nTwo.\n\n## 3. Confirm\n\nThree.\n\n## Read more\n\nLinks.\n"
	parts := solutionSteps(text)
	if len(parts) != 3 || strings.Join(parts, "") != text || !strings.HasPrefix(parts[1], "## 2.") || !strings.Contains(parts[2], "Links.") {
		t.Fatalf("got %d parts: %q", len(parts), parts)
	}

	store := state.Store{Dir: t.TempDir()}
	x := &task.Task{ID: "demo", Minutes: 10, Explanation: text, Checks: []task.Check{{Name: "It works", Points: 5}}}
	attempt := &state.Attempt{ID: "demo", StartedAt: time.Now()}
	attempt.Record([]state.Result{{Name: "It works", Points: 5}}, time.Now())
	save := func() {
		if err := store.Save(&state.State{Task: attempt}); err != nil {
			t.Fatal(err)
		}
	}
	save()
	var m model
	send := func(msg tea.Msg) string {
		next, _ := m.Update(msg)
		m = next.(model)
		return ansi.Strip(m.View().Content)
	}
	press := func(key rune) string { return send(tea.KeyPressMsg{Code: key, Text: string(key)}) }
	open := func() string {
		m = model{store: store, style: "notty", now: time.Now(), check: func() {},
			find: func(*state.Attempt) (*task.Task, error) { return x, nil }}
		m.load()
		send(tea.WindowSizeMsg{Width: 100, Height: 40})
		press('3')
		return press('y')
	}
	shows := func(step, s string, steps int, note string) {
		t.Helper()
		for i, title := range []string{"1. Look", "2. Repair", "3. Confirm"} {
			if got := strings.Contains(s, title); got != (i < steps) {
				t.Errorf("%s: %q on the screen is %v, want %d steps:\n%s", step, title, got, steps, s)
			}
		}
		if !strings.Contains(s, "Run every command on lab-cp.") || strings.Contains(s, "The reason.") != (note == "") {
			t.Errorf("%s: the reason must show only with every step, and the node always:\n%s", step, s)
		}
		if note == "" && strings.Contains(s, "next step") || !strings.Contains(s, note) {
			t.Errorf("%s: want the note %q:\n%s", step, note, s)
		}
	}
	shows("open", open(), 1, "Step 1 of 3.")
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	shows("enter", send(enter), 2, "Step 2 of 3.")
	press('1')
	shows("back from the task", press('3'), 2, "Step 2 of 3.")
	shows("the last one", send(enter), 3, "")
	shows("after the last one", send(enter), 3, "")
	open()
	shows("all", press('a'), 3, "")

	// In a small terminal, the new step is the first thing on the screen.
	open()
	send(tea.WindowSizeMsg{Width: 100, Height: 14})
	if s := send(enter); !strings.Contains(s, "2. Repair") || strings.Contains(s, "1. Look") {
		t.Errorf("it does not scroll to the new step:\n%s", s)
	}

	attempt.Record([]state.Result{{Name: "It works", Points: 5, Passed: true}}, time.Now())
	save()
	open()
	send(tea.WindowSizeMsg{Width: 100, Height: 40})
	shows("a solved task", press('3'), 3, "")
}

func TestShellInsideTheView(t *testing.T) {
	store := state.Store{Dir: t.TempDir()}
	if err := store.Save(&state.State{Task: &state.Attempt{ID: "demo", StartedAt: time.Now()}}); err != nil {
		t.Fatal(err)
	}
	x := &task.Task{ID: "demo", Minutes: 10, Statement: "Do it.", Checks: []task.Check{{Name: "It works", Points: 5}}}
	asked, fail := "", errors.New("the node does not run")
	m := model{store: store, style: "notty", now: time.Now(), check: func() {}, nodes: []string{"lab-cp", "lab-w1"},
		find: func(*state.Attempt) (*task.Task, error) { return x, nil },
		shell: func(node string) (*exec.Cmd, error) {
			asked = node
			return exec.Command("true"), fail
		}}
	m.load()
	var cmd tea.Cmd
	send := func(msg tea.Msg) string {
		var next tea.Model
		next, cmd = m.Update(msg)
		m = next.(model)
		return ansi.Strip(m.View().Content)
	}
	press := func(key rune) string { return send(tea.KeyPressMsg{Code: key, Text: string(key)}) }
	has := func(s, want string) {
		t.Helper()
		if !strings.Contains(s, want) {
			t.Errorf("%q is missing in:\n%s", want, s)
		}
	}
	has(send(tea.WindowSizeMsg{Width: 80, Height: 20}), "o shell")
	has(press('o'), "1 lab-cp   2 lab-w1")
	if press('x'); cmd != nil || m.asking != "" || m.tab != tabTask {
		t.Error("another key does not close the question")
	}
	press('o')
	if press('2'); cmd == nil || m.tab != tabTask {
		t.Fatal("2 does not open a shell")
	}
	has(send(cmd()), "the node does not run")
	if asked != "lab-w1" {
		t.Errorf("it opens %q, want lab-w1", asked)
	}
	has(press('1'), "o shell")

	// Only a yes leaves the task.
	has(press('x'), "Leave this task and delete its machines?")
	if press('q'); cmd != nil || m.asking != "" {
		t.Error("q is not a no")
	}
	press('x')
	if press('y'); !quits(cmd) || m.action != ViewLeave {
		t.Errorf("y gives %q", m.action)
	}

	fail = nil
	press('o')
	press('1')
	if send(cmd()); cmd == nil || asked != "lab-cp" {
		t.Errorf("it opens %q, want lab-cp", asked)
	}
	// A shell that ends with an error of its last command is not a problem.
	has(send(closedMsg{exec.Command("false").Run()}), "o shell")
	has(send(closedMsg{errors.New("no terminal")}), "no terminal")

	press('c')
	if press('o'); m.asking != "" {
		t.Error("it offers a shell during a check")
	}
}

func TestChecksNextToTheTask(t *testing.T) {
	store := state.Store{Dir: t.TempDir()}
	x := &task.Task{ID: "demo", Minutes: 10, Statement: "Do it.", Explanation: "Turn it on.", Checks: []task.Check{{Name: "It works", Points: 5}}}
	attempt := &state.Attempt{ID: "demo", StartedAt: time.Now()}
	save := func() {
		if err := store.Save(&state.State{Task: attempt}); err != nil {
			t.Fatal(err)
		}
	}
	save()
	m := model{store: store, style: "notty", now: time.Now(), check: func() {},
		find: func(*state.Attempt) (*task.Task, error) { return x, nil }}
	m.load()
	width, height := 170, 24
	send := func(msg tea.Msg) string {
		next, _ := m.Update(msg)
		m = next.(model)
		out := ansi.Strip(m.View().Content)
		if n := lipgloss.Height(out); n != height {
			t.Errorf("the view has %d lines, the terminal has %d", n, height)
		}
		for _, line := range strings.Split(out, "\n") {
			if lipgloss.Width(line) > width {
				t.Errorf("the line is wider than the terminal: %q", line)
			}
		}
		return out
	}
	press := func(key rune) string { return send(tea.KeyPressMsg{Code: key, Text: string(key)}) }
	both := func(step, s, a, b string, want bool) {
		t.Helper()
		if got := strings.Contains(s, a) && strings.Contains(s, b); got != want {
			t.Errorf("%s: %q and %q together is %v, want %v:\n%s", step, a, b, got, want, s)
		}
	}
	both("before a check", send(tea.WindowSizeMsg{Width: width, Height: height}), "Do it.", "You have not checked your work yet", true)

	attempt.Record([]state.Result{{Name: "It works", Points: 5, Expected: "on", Found: "off"}}, time.Now())
	save()
	both("a check", send(doneMsg{}), "Do it.", "✗ It works", true)
	press('3')
	both("the solution", press('y'), "Turn it on.", "✗ It works", true)
	if s := press('2'); strings.Count(s, "✗ It works") != 1 {
		t.Errorf("the checks do not show once:\n%s", s)
	}

	// Many checks do not push the rest of the screen away.
	var many []state.Result
	for range 30 {
		many = append(many, state.Result{Name: "One more", Points: 1})
	}
	attempt.Record(many, time.Now())
	save()
	both("many checks", press('1'), "Do it.", "Press 2 to see all of them.", false)
	both("many checks", send(tick(time.Now())), "Do it.", "Press 2 to see all of them.", true)

	width = 120
	both("an intermediate terminal", send(tea.WindowSizeMsg{Width: width, Height: height}), "Do it.", "One more", true)
	both("hide the panel", press('p'), "Do it.", "One more", false)
	both("show the panel", press('p'), "Do it.", "One more", true)
	width = 100
	both("a narrow terminal", send(tea.WindowSizeMsg{Width: width, Height: height}), "Do it.", "One more", false)
}

func TestEverySolutionHasSteps(t *testing.T) {
	all, err := task.Load(tasks.FS, lab.Nodes)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range all {
		if n := len(solutionSteps(x.Explanation)); n < 2 {
			t.Errorf("%s: the solution has %d step, so it shows all at once", x.ID, n)
		}
	}
}

func TestDocsOfAnExamWithoutBrowser(t *testing.T) {
	got := ansi.Strip(Docs(&task.Exam{Name: "LFCS", Offline: true}, 80))
	if !strings.Contains(got, "manual pages") || strings.Contains(got, "kubernetes.io") {
		t.Errorf("got %q, want only the manual pages", got)
	}
}

func TestDocsInsideTheView(t *testing.T) {
	store := state.Store{Dir: t.TempDir()}
	x := &task.Task{ID: "demo", Minutes: 10, Statement: "Do it.", Checks: []task.Check{{Name: "It works", Points: 5}},
		Exam: &task.Exam{Name: "CKA", Docs: []task.Doc{{Name: "Helm", URL: "https://helm.sh/docs/"}}}}
	if err := store.Save(&state.State{Task: &state.Attempt{ID: "demo", StartedAt: time.Now()}}); err != nil {
		t.Fatal(err)
	}
	m := model{store: store, style: "notty", now: time.Now(), check: func() {},
		find: func(*state.Attempt) (*task.Task, error) { return x, nil }}
	m.load()
	send := func(msg tea.Msg) string {
		next, _ := m.Update(msg)
		m = next.(model)
		return ansi.Strip(m.View().Content)
	}
	d := tea.KeyPressMsg{Code: 'd', Text: "d"}
	if s := send(tea.WindowSizeMsg{Width: 80, Height: 30}); !strings.Contains(s, "4 Docs") {
		t.Errorf("the tab does not show:\n%s", s)
	}
	if s := send(d); !strings.Contains(s, "https://helm.sh/docs/") || !strings.Contains(s, "open in the CKA") || strings.Contains(s, "Do it.") {
		t.Errorf("the sites do not show in place of the task:\n%s", s)
	}
	if s := send(d); strings.Contains(s, "helm.sh") || !strings.Contains(s, "Do it.") {
		t.Errorf("the task is not back:\n%s", s)
	}
}

func TestMarkdownForTheTerminal(t *testing.T) {
	source := "# Title\n\nRun `ls`:\n\n## Part\n\n```bash\n# look\nkubectl get pods -n shop \\\n  --as=<user> 'a b'\n```\n\n```yaml\nkey: value\n```\n\n- one\n- two\n"
	for _, style := range []string{"dark", "light"} {
		out := Markdown(source, style, 60)
		text := ansi.Strip(out)
		for _, mark := range []string{"#  ", "## ", "```", "`"} {
			if strings.Contains(text, mark) {
				t.Errorf("%s: the mark %q is still there:\n%s", style, mark, text)
			}
		}
		for _, want := range []string{" # look ", "kubectl get pods -n shop \\ ", "   --as=<user> 'a b' ", "key: value", "• two"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: %q is missing in:\n%s", style, want, text)
			}
		}
		blank := 0
		for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
			if n := lipgloss.Width(line); n > 60 {
				t.Errorf("%s: a line has %d columns, the terminal has 60: %q", style, n, line)
			}
			if blank++; strings.TrimSpace(line) != "" {
				blank = 0
			}
			if blank > 1 {
				t.Errorf("%s: two blank lines together:\n%s", style, text)
			}
		}
	}
	if out := Markdown(source, "notty", 60); strings.Contains(out, "\x1b") {
		t.Errorf("the output for a file has colors: %q", out)
	}
}
