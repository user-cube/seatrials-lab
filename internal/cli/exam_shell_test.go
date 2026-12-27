package cli

import (
	"slices"
	"testing"
	"time"
)

func TestShellForTheTimeLeft(t *testing.T) {
	if got := shellFor(90 * time.Second); !slices.Contains(got, "90") || got[0] != "timeout" {
		t.Errorf("got %q", got)
	}
	// For timeout, 0 is no limit.
	if got := shellFor(300 * time.Millisecond); !slices.Contains(got, "1") || slices.Contains(got, "0") {
		t.Errorf("got %q", got)
	}
}
