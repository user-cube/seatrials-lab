package progress

import (
	"math"
	"testing"
	"time"
)

func TestFraction(t *testing.T) {
	steps := []Step{{ID: "a", Estimate: 10 * time.Second}, {ID: "b", Estimate: 30 * time.Second}}
	cases := []struct {
		name        string
		current     int
		elapsed     time.Duration
		done, total int
		want        float64
	}{
		{"not started", -1, 0, 0, 0, 0},
		{"half of the first step", 0, 5 * time.Second, 0, 0, 0.125},
		{"a late step does not reach its end", 0, time.Minute, 0, 0, 0.2375},
		{"an exact count is better than the estimate", 1, 0, 1, 2, 0.60625},
		{"finished", 2, 0, 0, 0, 1},
	}
	for _, c := range cases {
		if got := Fraction(steps, c.current, c.elapsed, c.done, c.total); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
