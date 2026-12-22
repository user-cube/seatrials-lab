// Package update says when there is a newer release of the tool.
package update

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Latest is the page that redirects to the newest release. It needs no token
// and no API, and the request carries nothing about the user or the lab.
const Latest = "https://github.com/user-cube/seatrials-lab/releases/latest"

const (
	every   = 24 * time.Hour
	timeout = 2 * time.Second
)

// Checker asks for the newest release at most once a day, and remembers it.
type Checker struct {
	File string // where the last answer is kept
	URL  string
}

type answer struct {
	CheckedAt time.Time `json:"checkedAt"`
	Version   string    `json:"version,omitempty"`
}

// Newer returns the newest release if it is newer than the current version,
// or an empty text. It asks again only when the saved answer is old, or when
// now is true. Any problem, such as no network, means no answer.
func (c Checker) Newer(ctx context.Context, current string, now bool) string {
	if _, ok := parse(current); !ok {
		return "" // a local build
	}
	var last answer
	if raw, err := os.ReadFile(c.File); err == nil {
		_ = json.Unmarshal(raw, &last)
	}
	if age := time.Since(last.CheckedAt); now || age < 0 || age > every {
		// The attempt counts before the answer: the command can end first, and
		// a slow network must not hold back every command.
		last.CheckedAt = time.Now()
		c.save(last)
		if v, err := c.ask(ctx); err == nil {
			last.Version = v
			c.save(last)
		}
	}
	if !after(last.Version, current) {
		return ""
	}
	return last.Version
}

func (c Checker) ask(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, c.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "seatrials")
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	res.Body.Close()
	v := strings.TrimPrefix(path.Base(res.Header.Get("Location")), "v")
	if _, ok := parse(v); !ok {
		return "", errors.New("no release in the answer")
	}
	return v, nil
}

// save replaces the file in one move. Without it, the tool only asks again.
func (c Checker) save(a answer) {
	raw, err := json.Marshal(a)
	if err != nil || os.MkdirAll(filepath.Dir(c.File), 0o700) != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(c.File), "latest-*.tmp")
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(append(raw, '\n'))
	if tmp.Close() == nil && err == nil {
		_ = os.Rename(tmp.Name(), c.File)
	}
}

// parse reads a released version, such as 1.8.0. Others are local builds.
func parse(v string) (n [3]int, ok bool) {
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return n, false
	}
	for i, p := range parts {
		x, err := strconv.ParseUint(p, 10, 31)
		if err != nil {
			return n, false
		}
		n[i] = int(x)
	}
	return n, true
}

func after(a, b string) bool {
	x, okA := parse(a)
	y, okB := parse(b)
	if !okA || !okB {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

// Command is how to update the tool, from the path of its program.
func Command(program string) string {
	if real, err := filepath.EvalSymlinks(program); err == nil {
		program = real
	}
	if strings.Contains(program, "/Cellar/") {
		return "brew upgrade user-cube/tap/seatrials"
	}
	return "go install github.com/user-cube/seatrials-lab/cmd/seatrials@latest"
}
