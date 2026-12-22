package state

import "time"

// Exam is a mock exam: several tasks, one clock, and no results before the end.
type Exam struct {
	// ID is the exam it prepares for, such as cka.
	ID      string     `json:"id"`
	Minutes int        `json:"minutes"`
	Pass    int        `json:"pass"`
	Tasks   []ExamTask `json:"tasks"`
	// OneWay is true when the user can not go back to a task. Its VMs are then
	// not kept.
	OneWay bool `json:"oneWay,omitempty"`
	// At is the place of the task that the user is at, or wants to go to.
	At int `json:"at"`
	// Waiting is true when the clock does not run: the tool works, or the user
	// has not started the task.
	Waiting bool `json:"waiting,omitempty"`
	// Marking is true after the user ends the exam, until every task has its
	// points.
	Marking    bool       `json:"marking,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
}

// ExamTask is one task of a mock exam.
type ExamTask struct {
	ID string `json:"id"`
	// Weight is the part of the score. Only the proportion between the tasks counts.
	Weight float64 `json:"weight"`
	// Started is true after the user reads the task.
	Started bool `json:"started,omitempty"`
	// Flagged is a mark of the user, to come back later.
	Flagged bool `json:"flagged,omitempty"`
	// Kept is true when its VMs have another name, or are getting it.
	Kept bool `json:"kept,omitempty"`
	// Done is true when the results are final.
	Done    bool     `json:"done,omitempty"`
	Results []Result `json:"results,omitempty"`
	Seconds float64  `json:"seconds,omitempty"`
}

// Fraction is the part of the points that the task got, from 0 to 1.
func (t ExamTask) Fraction() float64 {
	got, total := Score(t.Results)
	if total == 0 {
		return 0
	}
	return float64(got) / float64(total)
}

// Running is true from the start of the exam to its end.
func (e *Exam) Running() bool { return e != nil && e.FinishedAt == nil }

// Place finds a task of the exam. It is -1 when the exam does not have it.
func (e *Exam) Place(a *Attempt) int {
	if a != nil {
		for i, t := range e.Tasks {
			if t.ID == a.ID {
				return i
			}
		}
	}
	return -1
}

// Next is the place of the first task after this one that the user has not
// started, or -1.
func (e *Exam) Next(place int) int {
	for i := range e.Tasks {
		if next := (place + 1 + i) % len(e.Tasks); next != place && !e.Tasks[next].Started {
			return next
		}
	}
	return -1
}

// Started is the number of tasks that the user has read.
func (e *Exam) Started() int {
	n := 0
	for _, t := range e.Tasks {
		if t.Started {
			n++
		}
	}
	return n
}

// Used is the time spent on the tasks. The time that the tool needs between
// them does not count.
func (e *Exam) Used(a *Attempt, now time.Time) time.Duration {
	used := 0.0
	for _, t := range e.Tasks {
		used += t.Seconds
	}
	if e.Running() && !e.Waiting && e.Place(a) >= 0 {
		used += now.Sub(a.StartedAt).Seconds()
	}
	return min(e.Limit(), time.Duration(used*float64(time.Second)))
}

// Pause stops the clock, and adds the time to the current task.
func (e *Exam) Pause(a *Attempt, now time.Time) {
	i := e.Place(a)
	if e.Waiting || i < 0 {
		return
	}
	e.Tasks[i].Seconds += (e.Used(a, now) - e.Used(nil, now)).Seconds()
	e.Waiting = true
}

// Limit is the time for the whole exam.
func (e *Exam) Limit() time.Duration { return time.Duration(e.Minutes) * time.Minute }

// Score is the percentage of the exam, from 0 to 100. It rounds down, so a
// score never looks like a pass when it is not.
func (e *Exam) Score() int {
	got, total := 0.0, 0.0
	for _, t := range e.Tasks {
		got += t.Weight * t.Fraction()
		total += t.Weight
	}
	if total == 0 {
		return 0
	}
	return int(100*got/total + 1e-9)
}

// Passed is true when the score is enough.
func (e *Exam) Passed() bool { return e.Score() >= e.Pass }
