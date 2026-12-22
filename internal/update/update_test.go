package update

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	asked, location := 0, "https://github.com/user-cube/seatrials-lab/releases/tag/v1.10.0"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		w.Header().Set("Location", location)
		w.WriteHeader(http.StatusFound)
	}))
	defer server.Close()
	c := Checker{File: filepath.Join(t.TempDir(), "new", "latest.json"), URL: server.URL}
	expect := func(what, current string, now bool, want string, wantAsked int) {
		t.Helper()
		if got := c.Newer(t.Context(), current, now); got != want || asked != wantAsked {
			t.Errorf("%s: got %q after %d requests, want %q after %d", what, got, asked, want, wantAsked)
		}
	}
	expect("a local build", "dev", false, "", 0)
	expect("a build of a commit", "1.9.1-0.20261222111013-ccf9698aa000", false, "", 0)
	expect("an old version", "1.9.0", false, "1.10.0", 1)
	expect("the saved answer", "1.9.0", false, "1.10.0", 1)
	expect("after the update", "1.10.0", false, "", 1)
	expect("a newer version than the release", "2.0.0", false, "", 1)
	location = "https://github.com/user-cube/seatrials-lab/releases/tag/v1.11.0"
	expect("asked now", "1.10.0", true, "1.11.0", 2)
	location = "https://github.com/login"
	expect("a strange answer keeps the last one", "1.10.0", true, "1.11.0", 3)
}

func TestNoNetwork(t *testing.T) {
	server := httptest.NewServer(nil)
	server.Close()
	c := Checker{File: filepath.Join(t.TempDir(), "latest.json"), URL: server.URL}
	if got := c.Newer(t.Context(), "1.0.0", false); got != "" {
		t.Errorf("got %q", got)
	}
	// The next command does not wait for the network again.
	if raw, err := os.ReadFile(c.File); err != nil || !strings.Contains(string(raw), "checkedAt") {
		t.Errorf("the attempt is not saved: %s %v", raw, err)
	}
}

func TestCommand(t *testing.T) {
	for program, want := range map[string]string{
		"/opt/homebrew/Cellar/seatrials/1.8.0/bin/seatrials": "brew upgrade user-cube/tap/seatrials",
		"/home/me/go/bin/seatrials":                          "go install github.com/user-cube/seatrials-lab/cmd/seatrials@latest",
	} {
		if got := Command(program); got != want {
			t.Errorf("%s: got %s", program, got)
		}
	}
}
