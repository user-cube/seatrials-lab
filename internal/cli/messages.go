package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/user-cube/seatrials-lab/internal/lab"
)

// Keep the original error (including command diagnostics) and suggest only
// non-destructive next actions. Exit codes are decided by Main, not here.
type usageError struct {
	error
	command string
}

func (e *usageError) Unwrap() error { return e.error }

func errorMessage(cmd *cobra.Command, err error) string {
	message := fmt.Sprintf("Error: %s\n", err)
	var usage *usageError
	switch {
	case errors.As(err, &usage):
		path := usage.command
		if path == "" {
			path = cmd.CommandPath()
		}
		message += "\nSee options and examples: " + path + " --help\n"
	case strings.HasPrefix(err.Error(), "unknown command "):
		message += "\nSee available commands: seatrials --help\n"
	case errors.Is(err, lab.ErrExam):
		message += "\nCheck the active exam: seatrials status\n"
	}
	return message
}
