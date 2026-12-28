package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/user-cube/seatrials-lab/internal/lab"
)

func TestHelpExamples(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"start", "--help"}, {"status", "--help"}, {"ssh", "--help"}} {
		cmd := root()
		cmd.SetArgs(args)
		var out strings.Builder
		cmd.SetOut(&out)
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "Examples:") || strings.Contains(out.String(), "\x1b[") {
			t.Errorf("%v: missing plain-text examples", args)
		}
	}
}

func TestActionableErrors(t *testing.T) {
	cmd := root()
	cmd.SetArgs([]string{"status", "--unknown"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("unknown flag accepted")
	}
	for _, want := range []string{"Error:", "unknown flag", "seatrials status --help"} {
		if !strings.Contains(errorMessage(cmd, err), want) {
			t.Errorf("missing error detail %q", want)
		}
	}
	for _, c := range []struct {
		err  error
		want string
	}{
		{errors.New(`unknown command "stats" for "seatrials"`), "seatrials --help"},
		{lab.ErrExam, "seatrials status"},
		{errors.New("original diagnostic"), "original diagnostic"},
	} {
		message := errorMessage(cmd, c.err)
		if !strings.Contains(message, c.want) {
			t.Errorf("missing recovery hint %q", c.want)
		}
		if strings.Contains(message, "seatrials reset") || strings.Contains(message, "seatrials delete") {
			t.Fatal("error suggests destructive recovery")
		}
	}
}
