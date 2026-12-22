package state

import (
	"testing"
	"time"
)

func TestExam(t *testing.T) {
	var none *Exam
	if none.Running() {
		t.Error("no exam runs")
	}
	begin := time.Now()
	half := []Result{{Points: 5, Passed: true}, {Points: 5}}
	full := []Result{{Points: 8, Passed: true}}
	e := &Exam{Minutes: 10, Pass: 66, At: 2, Tasks: []ExamTask{
		{ID: "a", Weight: 30, Started: true, Results: full, Seconds: 60},
		{ID: "b", Weight: 10, Started: true, Results: half, Seconds: 30},
		{ID: "c", Weight: 10, Started: true},
		{ID: "d", Weight: 0},
	}}
	a := &Attempt{ID: "c", StartedAt: begin}
	if got := e.Used(a, begin.Add(time.Minute)); got != 150*time.Second {
		t.Errorf("used %s", got)
	}
	if got := e.Used(&Attempt{ID: "other", StartedAt: begin}, begin.Add(time.Minute)); got != 90*time.Second {
		t.Errorf("used %s with a task of no exam", got)
	}
	if got := e.Used(a, begin.Add(time.Hour)); got != 10*time.Minute {
		t.Errorf("used %s, more than the limit", got)
	}
	// A pause keeps the time, and the clock stands still. A second one adds nothing.
	for range 2 {
		e.Pause(a, begin.Add(time.Minute))
		if got := e.Used(a, begin.Add(time.Hour)); got != 150*time.Second || e.Tasks[2].Seconds != 60 {
			t.Errorf("used %s after a pause, %v s for the task", got, e.Tasks[2].Seconds)
		}
	}
	// 30 of 30, 5 of 10 and nothing of 10.
	if got := e.Score(); got != 70 || !e.Passed() {
		t.Errorf("got %d%%", got)
	}
	e.Tasks[0].Weight = 20 // 25 of 40 is 62.5
	if got := e.Score(); got != 62 || e.Passed() {
		t.Errorf("got %d%%", got)
	}
	if e.Started() != 3 || e.Next(2) != 3 || e.Next(0) != 3 || e.Next(3) != -1 {
		t.Errorf("started %d, next %d %d %d", e.Started(), e.Next(2), e.Next(0), e.Next(3))
	}
}
