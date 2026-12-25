package state

import (
	"testing"
	"time"
)

func TestClockStopsWhenEveryCheckPasses(t *testing.T) {
	start := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	a := &Attempt{StartedAt: start}
	a.Record([]Result{{Points: 2, Passed: true}, {Points: 3}}, start.Add(5*time.Minute))
	if a.FinishedAt != nil {
		t.Fatal("finished with a failed check")
	}
	a.Record([]Result{{Points: 2, Passed: true}, {Points: 3, Passed: true}}, start.Add(8*time.Minute))
	a.Record([]Result{{Points: 2, Passed: true}, {Points: 3, Passed: true}}, start.Add(20*time.Minute))
	if got := a.Elapsed(start.Add(time.Hour)); got != 8*time.Minute {
		t.Errorf("elapsed is %s", got)
	}
}

func TestSaveAndLoad(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	empty, err := s.Load()
	if err != nil || empty.Task != nil || empty.Bases == nil {
		t.Fatalf("empty state: %+v, %v", empty, err)
	}
	empty.Lab, empty.Task = "cluster", &Attempt{ID: "x", StartedAt: time.Now()}
	if err := s.Save(empty); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil || got.Lab != "cluster" || got.Task.ID != "x" {
		t.Fatalf("loaded state: %+v, %v", got, err)
	}
}

func TestLockIsExclusive(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	unlock, err := s.Lock()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Lock(); err == nil {
		t.Fatal("a second lock was given")
	}
	unlock()
	again, err := s.Lock()
	if err != nil {
		t.Fatal(err)
	}
	again()
}

func TestKeepTheBestResult(t *testing.T) {
	st := &State{}
	attempt := func(passed bool, minutes int) *Attempt {
		start := time.Now().Add(-time.Hour)
		a := &Attempt{ID: "x", StartedAt: start}
		a.Record([]Result{{Points: 2, Passed: true}, {Points: 3, Passed: passed}}, start.Add(time.Duration(minutes)*time.Minute))
		return a
	}
	st.Keep(attempt(false, 1))
	if b := st.Best["x"]; b.Points != 2 || b.Solved() {
		t.Errorf("first result: %+v", b)
	}
	st.Keep(attempt(true, 9))
	st.Keep(attempt(true, 5))
	st.Keep(attempt(true, 7))
	st.Keep(attempt(false, 1))
	if b := st.Best["x"]; !b.Solved() || b.Seconds != 300 || b.At == nil {
		t.Errorf("best result: %+v", b)
	}
}
