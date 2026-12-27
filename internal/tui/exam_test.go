package tui

import (
	"os/exec"
	"strings"
	"testing"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/user-cube/seatrials-lab/internal/state"
	"github.com/user-cube/seatrials-lab/internal/task"
)

// examTest makes an exam with three tasks. The user is at the second one, which
// is ready and waits.
func examTest(t *testing.T, oneWay bool) (open func(width int) examModel, saved func() *state.State) {
	t.Helper()
	store := state.Store{Dir: t.TempDir()}
	x := &task.Exam{ID: "cka", Name: "CKA", Domains: map[string]int{"Storage": 100}, Docs: []task.Doc{{Name: "Helm", URL: "https://helm.sh/docs/"}}}
	var all []*task.Task
	for _, id := range []string{"secret-a", "secret-b", "secret-c"} {
		all = append(all, &task.Task{ID: id, Title: "Secret title", Domain: "Storage", Minutes: 10, Statement: "Do the thing.", Exam: x})
	}
	err := store.Save(&state.State{
		Exam: &state.Exam{ID: "cka", Minutes: 20, Pass: 66, Waiting: true, At: 1, OneWay: oneWay, Tasks: []state.ExamTask{
			{ID: "secret-a", Weight: 50, Started: true, Seconds: 300}, {ID: "secret-b", Weight: 25}, {ID: "secret-c", Weight: 25}}},
		Task: &state.Attempt{ID: "secret-b", StartedAt: time.Now().Add(-time.Hour)},
	})
	if err != nil {
		t.Fatal(err)
	}
	saved = func() *state.State {
		st, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	return func(width int) examModel {
		m := newExam(store, all, saved())
		m.style = "notty"
		next, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 20})
		return next.(examModel)
	}, saved
}

func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

// press types the keys, and says if the last one closes the view.
func press(m examModel, keys ...rune) (examModel, bool) {
	quit := false
	for _, r := range keys {
		msg := tea.KeyPressMsg{Code: r, Text: string(r)}
		if !unicode.IsPrint(r) {
			msg.Text = ""
		}
		next, cmd := m.Update(msg)
		m, quit = next.(examModel), quits(cmd)
	}
	return m, quit
}

func has(t *testing.T, m examModel, wants ...string) {
	t.Helper()
	s := ansi.Strip(m.View().Content)
	for _, want := range wants {
		if !strings.Contains(s, want) {
			t.Errorf("%q is missing in:\n%s", want, s)
		}
	}
	if strings.Contains(strings.ToLower(s), "secret") {
		t.Errorf("the name of a task shows in:\n%s", s)
	}
	if n := lipgloss.Height(s); n != m.height {
		t.Errorf("the view has %d lines, the terminal has %d", n, m.height)
	}
	for _, line := range strings.Split(s, "\n") {
		if lipgloss.Width(line) > m.width {
			t.Errorf("the line is wider than the terminal: %q", line)
		}
	}
}

func TestExamTask(t *testing.T) {
	open, saved := examTest(t, false)
	// While the task waits, the clock stands still and the text does not show.
	m := open(60)
	has(t, m, "Task 2 of 3", "Task 2 is ready.", "15:00 left", "stopped", "1 of 3 opened")
	if strings.Contains(m.View().Content, "Do the thing") {
		t.Error("the task shows before its clock starts")
	}
	m, _ = press(m, tea.KeyEnter)
	st := saved()
	if st.Exam.Waiting || !st.Exam.Tasks[1].Started || time.Since(st.Task.StartedAt) > time.Minute {
		t.Error("the clock did not start")
	}
	for _, width := range []int{40, 60, 160} {
		next, _ := open(width).Update(tick(st.Task.StartedAt.Add(time.Minute)))
		has(t, next.(examModel), "Do the thing.", "14:00 left", "25% of the exam")
	}

	// The sites that the exam can open take the place of the task or the list.
	for _, width := range []int{40, 80, 160} {
		docs, quit := press(open(width), 'l', 'd')
		if quit || docs.tab == examAll {
			t.Error("d does not open the sites from the list")
		}
		has(t, docs, "https://helm.sh/docs/", "1 back to the task")
		for _, key := range []rune{'d', 'q', tea.KeyEnter} {
			back, quit := press(docs, key)
			if quit {
				t.Errorf("%q closes the exam", key)
			}
			has(t, back, "Do the thing.")
		}
	}
	has(t, open(80), "e end", "q close")

	// The list marks a task and goes to another one. It asks nothing.
	list, _ := press(open(100), 'l')
	has(t, list, "Task 1", "open for 05:00", "open now", "not open yet", "Storage")
	list, _ = press(list, 'k', 'm')
	if st := saved(); !st.Exam.Tasks[0].Flagged || st.Exam.Tasks[1].Flagged {
		t.Error("the mark is not on the first task")
	}
	has(t, list, "⚑")
	if to, quit := press(list, tea.KeyEnter); !quit || to.action != ExamGo || to.to != 0 {
		t.Errorf("enter gives %d to %d", to.action, to.to)
	}
	if back, quit := press(list, 'j', tea.KeyEnter); quit || back.tab == examAll {
		t.Error("the current task does not open")
	}
	if back, quit := press(list, 'q'); quit || back.tab == examAll {
		t.Error("q in the list closes the exam")
	}
	if next, quit := press(open(80), 'n'); !quit || next.action != ExamGo || next.to != 2 {
		t.Errorf("n gives %d to %d", next.action, next.to)
	}

	has(t, open(120), "p previous task", "n next task", "1-3 tabs")
	if back, quit := press(open(80), 'p'); !quit || back.action != ExamGo || back.to != 0 {
		t.Errorf("p gives %d to %d", back.action, back.to)
	}
	for _, waiting := range []bool{false, true} {
		narrow := open(80)
		narrow.exam.Waiting = waiting
		has(t, narrow, "p prev", "n next", "m mark", "1-3 tabs", "e end", "q close")
	}
	first := open(120)
	first.exam.At = 0
	if strings.Contains(ansi.Strip(first.View().Content), "previous task") {
		t.Error("the first task offers a previous one")
	}
	if _, quit := press(first, 'p'); quit {
		t.Error("p leaves the first task")
	}

	// Only a yes ends the exam.
	asked, quit := press(open(120), 'e')
	if quit {
		t.Error("e does not ask")
	}
	has(t, asked, "End the exam now?", "not opened 1 of the tasks")
	if no, quit := press(asked, 'q'); quit || no.asking != ExamClose {
		t.Error("q is not a no")
	}
	if yes, quit := press(asked, 'y'); !quit || yes.action != ExamEnd {
		t.Errorf("y gives %d", yes.action)
	}
	left, quit := press(open(120), 'x')
	if quit {
		t.Error("x does not ask")
	}
	has(t, left, "without a score")
	if yes, quit := press(left, 'y'); !quit || yes.action != ExamLeave {
		t.Errorf("y gives %d", yes.action)
	}
	if closed, quit := press(open(80), 'q'); !quit || closed.action != ExamClose {
		t.Error("q does not close")
	}

	end, cmd := open(80).Update(tick(st.Task.StartedAt.Add(15 * time.Minute)))
	if !quits(cmd) || end.(examModel).action != ExamTimeUp {
		t.Error("the exam goes on after the time is up")
	}
	st = saved()
	st.Exam.Tasks[2].Started = true
	if err := m.store.Save(st); err != nil {
		t.Fatal(err)
	}
	if all, quit := press(open(80), 'n'); quit || all.tab != examAll {
		t.Error("n does not open the list when every task has been open")
	}
	if err := m.store.Save(&state.State{Task: st.Task}); err != nil {
		t.Fatal(err)
	}
	if end, cmd := m.Update(tick(time.Now())); !quits(cmd) || end.(examModel).err == nil {
		t.Error("the view stays open after another command ended the exam")
	}
}

func TestExamOneWay(t *testing.T) {
	open, saved := examTest(t, true)
	if m, quit := press(open(80), 'n'); quit || m.asking != ExamClose {
		t.Error("a task that has not started can be handed in")
	}
	m, _ := press(open(80), tea.KeyEnter)
	if list, quit := press(m, 'l', 'k', tea.KeyEnter); quit || list.tab == examAll {
		t.Error("the list goes back to a task")
	}
	if _, quit := press(m, 'p'); quit {
		t.Error("p goes back to a task")
	}
	if _, _ = press(m, 'm'); saved().Exam.Tasks[1].Flagged {
		t.Error("a mark has no use without a way back")
	}
	asked, quit := press(m, 'n')
	if quit {
		t.Error("n does not ask")
	}
	has(t, asked, "You can not come back")
	if yes, quit := press(asked, 'y'); !quit || yes.action != ExamGo || yes.to != 2 {
		t.Errorf("y gives %d to %d", yes.action, yes.to)
	}
}

func TestExamTabs(t *testing.T) {
	open, _ := examTest(t, false)
	m := open(80)
	has(t, m, "1 Task", "2 All tasks", "3 Docs")
	for _, step := range []struct {
		key  rune
		want string
	}{{'2', "not open yet"}, {'3', "https://helm.sh/docs/"}, {'1', "Task 2 is ready."}, {tea.KeyRight, "not open yet"}, {tea.KeyLeft, "Task 2 is ready."}} {
		m, _ = press(m, step.key)
		has(t, m, step.want)
	}
	// A wide terminal has the list next to the task, and only once.
	wide := open(150)
	has(t, wide, "Task 2 is ready.", "open for 05:00")
	wide, _ = press(wide, '2')
	has(t, wide, "open for 05:00", "Storage")
	if n := strings.Count(ansi.Strip(wide.View().Content), "open for 05:00"); n != 1 {
		t.Errorf("the list shows %d times", n)
	}
}

func TestExamShell(t *testing.T) {
	open, saved := examTest(t, false)
	asked, left := "", time.Duration(0)
	start := func() examModel {
		m := open(80)
		m.nodes = []string{"lab-cp", "lab-w1"}
		m.shell = func(node string, d time.Duration) (*exec.Cmd, error) {
			asked, left = node, d
			return exec.Command("true"), nil
		}
		return m
	}
	// A shell while the clock stands still is time for free.
	m, _ := press(start(), 'o')
	if m.choosing {
		t.Error("a shell opens before the clock starts")
	}
	has(t, m, "after you start the clock")
	m, _ = press(m, tea.KeyEnter, 'o')
	has(t, m, "1 lab-cp   2 lab-w1")
	if no, _ := press(m, 'x'); no.choosing || no.tab != examTask {
		t.Error("another key does not close the question")
	}
	next, cmd := m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	if cmd == nil || next.(examModel).tab != examTask {
		t.Fatal("2 does not open a shell")
	}
	if msg, ok := cmd().(shellMsg); !ok || msg.cmd == nil || asked != "lab-w1" || left > 15*time.Minute || left < 14*time.Minute {
		t.Errorf("it opens %q for %s", asked, left)
	}
	if next, cmd = next.Update(closedMsg{}); quits(cmd) {
		t.Error("the view closes after the shell")
	}

	// The time ends while the shell is open.
	st := saved()
	st.Task.StartedAt = time.Now().Add(-16 * time.Minute)
	if err := m.store.Save(st); err != nil {
		t.Fatal(err)
	}
	if end, cmd := next.Update(closedMsg{}); !quits(cmd) || end.(examModel).action != ExamTimeUp {
		t.Error("the exam goes on after the time ended in a shell")
	}
}

func finishedExam() (*state.Exam, []*task.Task) {
	x := &task.Exam{ID: "cka", Name: "CKA", Domains: map[string]int{"Storage": 40, "Networking": 60}}
	tasks := []*task.Task{
		{ID: "disk", Title: "A disk", Domain: "Storage", Minutes: 5, Exam: x},
		{ID: "unused", Title: "Not in the exam", Domain: "Storage", Minutes: 5, Exam: x},
		{ID: "net", Title: "A net", Domain: "Networking", Minutes: 10, Exam: x},
		{ID: "dns", Title: "A name", Domain: "Networking", Minutes: 10, Exam: x},
	}
	now := time.Now()
	e := &state.Exam{ID: "cka", Minutes: 25, Pass: 66, FinishedAt: &now, Tasks: []state.ExamTask{
		{ID: "net", Weight: 30, Started: true, Seconds: 90, Results: []state.Result{{Name: "Good", Points: 1, Passed: true}, {Name: "Bad", Points: 1, Expected: "yes", Found: "no"}}},
		{ID: "disk", Weight: 40, Started: true, Seconds: 30, Results: []state.Result{{Name: "All", Points: 3, Passed: true}}},
		{ID: "dns", Weight: 30},
	}}
	return e, tasks
}

func TestExamReport(t *testing.T) {
	e, tasks := finishedExam()
	s := ansi.Strip(ExamReport(e, tasks, 80))
	for _, want := range []string{"NOT PASSED", "55%", "66% to pass", "02:00 of 25:00", "Storage 100%", "Networking 25%",
		"✓ disk  3 of 3 points", "◐ net  1 of 2 points", "✗ dns  not opened", "✗ Bad", "found    no", "seatrials solution <task>"} {
		if !strings.Contains(s, want) {
			t.Errorf("%q is missing in:\n%s", want, s)
		}
	}
	for _, not := range []string{"unused", "Good"} {
		if strings.Contains(s, not) {
			t.Errorf("%q is in:\n%s", not, s)
		}
	}
	e.Pass = 50
	if s := ansi.Strip(ExamReport(e, tasks, 80)); strings.Contains(s, "NOT PASSED") || !strings.Contains(s, "PASSED") {
		t.Errorf("not passed:\n%s", s)
	}
}

func TestExamResults(t *testing.T) {
	e, tasks := finishedExam()
	tasks[0].Explanation, tasks[2].Statement, tasks[2].Explanation = "Fix the disk.", "Join the net.", "Fix the net."
	open := func(width, height int) resultsModel {
		m := newResults(e, tasks)
		m.style = "notty"
		next, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: height})
		return next.(resultsModel)
	}
	press := func(m resultsModel, keys ...rune) (resultsModel, bool) {
		quit := false
		for _, r := range keys {
			msg := tea.KeyPressMsg{Code: r, Text: string(r)}
			if !unicode.IsPrint(r) {
				msg.Text = ""
			}
			next, cmd := m.Update(msg)
			m, quit = next.(resultsModel), quits(cmd)
		}
		return m, quit
	}
	shows := func(m resultsModel, wants ...string) {
		t.Helper()
		s := ansi.Strip(m.View().Content)
		for _, want := range wants {
			if !strings.Contains(s, want) {
				t.Errorf("%q is missing in:\n%s", want, s)
			}
		}
		if n := lipgloss.Height(s); n != m.height {
			t.Errorf("the view has %d lines, the terminal has %d:\n%s", n, m.height, s)
		}
		for _, line := range strings.Split(s, "\n") {
			if lipgloss.Width(line) > m.width {
				t.Errorf("the line is wider than the terminal: %q", line)
			}
		}
	}
	for _, width := range []int{40, 80, 160} {
		m := open(width, 24)
		shows(m, "NOT PASSED", "55%", "Storage 100%", "Networking 25%", "disk", "net", "dns")
		if strings.Contains(m.View().Content, "unused") {
			t.Error("a task that is not in the exam shows")
		}
	}
	// A wide terminal shows the checks of the selected task.
	wide, _ := press(open(160, 24), 'j')
	shows(wide, "✗ Bad", "found    no", "✓ Good")

	m, _ := press(open(80, 24), 'j', tea.KeyEnter)
	shows(m, "net", "1 of 2 points", "Task 2 of 3", "✗ Bad", "seatrials start net")
	m, _ = press(m, '2')
	shows(m, "Join the net.")
	m, _ = press(m, '3')
	shows(m, "Fix the net.")
	m, _ = press(m, 'n')
	shows(m, "Task 3 of 3", "You did not open this task.")
	if m, _ = press(m, 'n'); m.selected != 2 {
		t.Error("n goes past the last task")
	}
	m, quit := press(m, 'q')
	if quit || m.open {
		t.Error("q does not go back to the results")
	}
	shows(m, "NOT PASSED")
	if _, quit = press(m, 'q'); !quit {
		t.Error("q does not close the results")
	}
	// The selected task shows in a small terminal.
	small, _ := press(open(60, 9), 'G')
	shows(small, "dns")
}
