package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/user-cube/seatrials-lab/internal/state"
)

const (
	resultsApp  = "seatrials-lab" // the website looks for this name
	resultsFile = "seatrials-results.json"
)

// results is the file that the website imports.
type results struct {
	App     string                `json:"app"`
	Version int                   `json:"version"`
	Saved   time.Time             `json:"saved"`
	Tasks   map[string]state.Best `json:"tasks"`
}

func resultsCmd() *cobra.Command {
	return &cobra.Command{
		Use: "results [file]", Args: cobra.MaximumNArgs(1),
		Short: "Save your best results in a file, to import them on the website",
		Long: "Save your best results, of every exam, in a file. Import it on https://seatrials.ruicoelho.dev to see your weakest domains and what to practice next.\n\n" +
			"The file has only the names of the tasks, the points, the times and the dates. With \"-\" in place of the file, the command prints it.",
		Example: "  seatrials results\n  seatrials results - | pbcopy",
		RunE: func(cmd *cobra.Command, args []string) error {
			l, err := newLab()
			if err != nil {
				return err
			}
			st, err := l.Store.Load()
			if err != nil {
				return err
			}
			if len(st.Best) == 0 {
				return errors.New("there are no results yet: solve a task first, for example with \"seatrials cka\"")
			}
			text, err := json.MarshalIndent(results{resultsApp, 1, time.Now().UTC().Truncate(time.Second), st.Best}, "", "  ")
			if err != nil {
				return err
			}
			text = append(text, '\n')
			name := resultsFile
			if len(args) == 1 {
				name = args[0]
			}
			if name == "-" {
				_, err := cmd.OutOrStdout().Write(text)
				return err
			}
			if err := replaceable(name); err != nil {
				return err
			}
			if err := os.WriteFile(name, text, 0o644); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "Saved in %s. To see what to practice next, open your exam on https://seatrials.ruicoelho.dev and choose \"Import lab results\".\n", name)
			return nil
		},
	}
}

// replaceable refuses to write over a file that is not from this command.
func replaceable(name string) error {
	text, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var old results
	if json.Unmarshal(text, &old) != nil || old.App != resultsApp {
		return fmt.Errorf("%s already exists, and it is not a file with results: choose another name", name)
	}
	return nil
}
