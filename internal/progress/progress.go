// Package progress describes long work as a list of steps, so the terminal can
// show how far it is.
package progress

import "time"

// Step is one part of the work.
type Step struct {
	ID    string
	Title string
	// Estimate is how long the step should take. The lab replaces it with
	// the time that the step took before on this computer.
	Estimate time.Duration
	// Containers is true if the step waits for the containers of the cluster,
	// and Count gives the ones that are ready.
	Containers bool
	// Expected is how many containers there were the time before, or 0.
	Expected int
}

// Reporter gets the events of the work.
type Reporter interface {
	// Plan gives every step, before the first one begins.
	Plan(steps []Step)
	// Begin ends the current step and begins another one.
	Begin(id string)
	// Detail is a short line about the current step.
	Detail(text string)
	// Count is the exact progress of the current step, when it is known.
	Count(done, total int)
}

// Fraction is the progress of the whole plan, from 0 to 1. The step at the
// index current has run for elapsed. If total is 0, its share comes from the
// estimate and never reaches the end of the step.
func Fraction(steps []Step, current int, elapsed time.Duration, done, total int) float64 {
	var all, past float64
	for i, s := range steps {
		all += s.Estimate.Seconds()
		if i < current {
			past += s.Estimate.Seconds()
		}
	}
	if all == 0 || current >= len(steps) {
		return 1
	}
	if current < 0 {
		return 0
	}
	estimate := steps[current].Estimate.Seconds()
	share := 0.0
	if estimate > 0 {
		share = min(elapsed.Seconds()/estimate, 0.95)
	}
	if total > 0 {
		share = max(share, float64(done)/float64(total)*0.95)
	}
	return (past + share*estimate) / all
}
