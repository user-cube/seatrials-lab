// Package state keeps what the tool knows between commands, in one JSON file.
// The view and the check command share it, so they can run in any two terminals.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// State is the content of state.json.
type State struct {
	// Lab is the kind of lab the VMs hold, or empty when they are not usable.
	Lab string `json:"lab,omitempty"`
	// Bases maps each finished base image to the fingerprint of its sources.
	Bases map[string]string `json:"bases,omitempty"`
	Task  *Attempt          `json:"task,omitempty"`
	// Open is the lab without a task, next to the one of the tasks.
	Open *Open `json:"open,omitempty"`
	// Saves are the copies of the open lab that the user made, by name.
	Saves map[string]*Save `json:"saves,omitempty"`
	// Repaired has the faults that the user found, by id.
	Repaired []string `json:"repaired,omitempty"`
	// Exam is the mock exam in progress, or the last one that ended.
	Exam *Exam `json:"exam,omitempty"`
	// Best keeps the best result of each task.
	Best map[string]Best `json:"best,omitempty"`
	// Tutorial is true after the user solves the task of the tutorial.
	Tutorial bool `json:"tutorial,omitempty"`
	// Seconds is how long each step of the setup took the last time.
	Seconds map[string]float64 `json:"seconds,omitempty"`
	// Containers is how many containers each step waited for the last time.
	Containers map[string]int `json:"containers,omitempty"`
}

// New is true until the user does something with the tasks.
func (s *State) New() bool {
	return !s.Tutorial && s.Task == nil && s.Exam == nil && len(s.Best) == 0
}

// Open is a lab that the user shapes: a number of nodes, with a cluster or
// without one.
type Open struct {
	Masters int  `json:"masters"`
	Workers int  `json:"workers"`
	Empty   bool `json:"empty,omitempty"`
	// Tools lists the tools that the cluster has, such as "helm,falco".
	Tools string `json:"tools,omitempty"`
	// Version is the minor version of Kubernetes that the cluster started with.
	Version string `json:"version,omitempty"`
	// Fault is what is broken on purpose, until the user repairs it.
	Fault *Fault `json:"fault,omitempty"`
	// Ready is false until every VM is complete.
	Ready bool `json:"ready,omitempty"`
}

// Fault is a problem that the tool made in the open lab.
type Fault struct {
	ID string `json:"id"`
	// Node is where the problem is.
	Node  string    `json:"node"`
	At    time.Time `json:"at"`
	Hints int       `json:"hints,omitempty"`
	// Half is true until the problem is complete.
	Half bool `json:"half,omitempty"`
}

// Save is a copy of the open lab, to go back to.
type Save struct {
	Open Open      `json:"open"`
	At   time.Time `json:"at"`
}

// Same is true when both have the same nodes.
func (o *Open) Same(other *Open) bool {
	return o.Masters == other.Masters && o.Workers == other.Workers && o.Empty == other.Empty && o.Tools == other.Tools && o.Minor() == other.Minor()
}

// Minor is the version of Kubernetes. The first open labs did not write it,
// and all of them had 1.37.
func (o *Open) Minor() string {
	if o.Version == "" && !o.Empty {
		return "1.37"
	}
	return o.Version
}

// Best is the best result of a task.
type Best struct {
	Points  int     `json:"points"`
	Total   int     `json:"total"`
	Seconds float64 `json:"seconds"`
	// At is when the user last checked the task, also when that result was not
	// better. Results from older versions do not have it.
	At *time.Time `json:"at,omitempty"`
}

// Solved is true when every check passed.
func (b Best) Solved() bool { return b.Total > 0 && b.Points == b.Total }

// Keep saves the result of an attempt if it is the best one: more points, or
// the same points in less time.
func (s *State) Keep(a *Attempt) {
	points, total := Score(a.Results)
	now := time.Now().UTC().Truncate(time.Second)
	next := Best{Points: points, Total: total, Seconds: a.Elapsed(time.Now()).Seconds(), At: &now}
	old, ok := s.Best[a.ID]
	if ok && old.Total == total && (old.Points > points || old.Points == points && old.Seconds <= next.Seconds) {
		old.At = &now
		next = old
	}
	if s.Best == nil {
		s.Best = map[string]Best{}
	}
	s.Best[a.ID] = next
}

// Attempt is the task in progress.
type Attempt struct {
	ID string `json:"id"`
	// Exam is the one that the user chose the task from. Several can have it.
	Exam       string     `json:"exam,omitempty"`
	StartedAt  time.Time  `json:"startedAt"`
	CheckedAt  *time.Time `json:"checkedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	Results    []Result   `json:"results,omitempty"`
}

// Result is the outcome of one check.
type Result struct {
	Name     string `json:"name"`
	Points   int    `json:"points"`
	Passed   bool   `json:"passed"`
	Expected string `json:"expected,omitempty"`
	Found    string `json:"found,omitempty"`
}

// Elapsed is the time spent on the task. It stops when every check passes.
func (a *Attempt) Elapsed(now time.Time) time.Duration {
	if a.FinishedAt != nil {
		now = *a.FinishedAt
	}
	return now.Sub(a.StartedAt).Truncate(time.Second)
}

// Record saves the results of a check. The clock stops the first time that
// every check passes, and stays there.
func (a *Attempt) Record(results []Result, now time.Time) {
	a.Results, a.CheckedAt = results, &now
	if got, total := Score(results); got == total && a.FinishedAt == nil {
		a.FinishedAt = &now
	}
}

// Score adds up the points of the checks that passed.
func Score(results []Result) (got, total int) {
	for _, r := range results {
		total += r.Points
		if r.Passed {
			got += r.Points
		}
	}
	return got, total
}

// Store reads and writes the state in a folder.
type Store struct{ Dir string }

func (s Store) path() string { return filepath.Join(s.Dir, "state.json") }

// Load returns the saved state, or an empty one if there is none.
func (s Store) Load() (*State, error) {
	st := &State{Bases: map[string]string{}}
	raw, err := os.ReadFile(s.path())
	if errors.Is(err, fs.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, st); err != nil {
		return nil, fmt.Errorf("%s: %w", s.path(), err)
	}
	if st.Bases == nil {
		st.Bases = map[string]string{}
	}
	return st, nil
}

// Save replaces the state file in one move, so a reader never sees half of it.
func (s Store) Save(st *State) error {
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.Dir, "state-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path())
}

// Lock stops two commands from changing the lab at the same time.
func (s Store) Lock() (unlock func(), err error) {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(s.Dir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, errors.New("another seatrials command is using the lab, wait for it to finish")
	}
	return func() { f.Close() }, nil
}
