// Package fault has the surprises for an open lab: each one breaks a cluster in
// one way, and knows how to see that it works again.
package fault

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/user-cube/seatrials-lab/internal/state"
)

//go:embed faults
var files embed.FS

//go:embed lib.sh
var lib string

// Cleanup removes what the faults add to a cluster.
const Cleanup = `kubectl delete namespace tidepool --ignore-not-found --wait=false >&2
kubectl delete validatingwebhookconfiguration tidepool-policy --ignore-not-found >&2`

// Healthy fails when a cluster already has a problem.
var Healthy = lib + "\nnodes_ready"

// Fault is one way to break a cluster. In its texts, {{node}} is the node with
// the problem.
type Fault struct {
	ID string `yaml:"-"`
	// Title says what the problem was, so only the end shows it.
	Title string `yaml:"title"`
	// Symptom is what the user sees, and what to reach.
	Symptom string   `yaml:"symptom"`
	Hints   []string `yaml:"hints"`
	// Runs is where the scripts run: on the first master, or on a node, which
	// is a worker if there is one.
	Runs string `yaml:"runs"`
	// Single needs only one master: with more, the others take over.
	Single bool `yaml:"single"`
	// Worker needs a worker, and Calico a lab without Cilium.
	Worker bool `yaml:"worker"`
	Calico bool `yaml:"calico"`

	Break, Fix, Check, Solution string `yaml:"-"`
}

// Load reads every fault.
func Load() ([]*Fault, error) {
	dirs, err := fs.ReadDir(files, "faults")
	if err != nil {
		return nil, err
	}
	var all []*Fault
	for _, dir := range dirs {
		f, err := load(dir.Name())
		if err != nil {
			return nil, fmt.Errorf("fault %s: %w", dir.Name(), err)
		}
		all = append(all, f)
	}
	return all, nil
}

func load(id string) (*Fault, error) {
	f := &Fault{ID: id}
	read := func(name string) ([]byte, error) { return files.ReadFile(path.Join("faults", id, name)) }
	raw, err := read("fault.yaml")
	if err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(f); err != nil {
		return nil, err
	}
	for name, to := range map[string]*string{"break.sh": &f.Break, "fix.sh": &f.Fix, "check.sh": &f.Check, "solution.md": &f.Solution} {
		body, err := read(name)
		if err != nil {
			return nil, err
		}
		*to = string(body)
		if strings.HasSuffix(name, ".sh") {
			*to = lib + "\n" + *to
		}
	}
	if f.Title == "" || f.Symptom == "" || len(f.Hints) == 0 || (f.Runs != "master" && f.Runs != "node") {
		return nil, fmt.Errorf("title, symptom, hints, and runs with master or node are required")
	}
	return f, nil
}

// Fits is true when the fault shows in this open lab.
func (f *Fault) Fits(o *state.Open, cilium bool) bool {
	return !o.Empty && (!f.Single || o.Masters == 1) && (!f.Worker || o.Workers > 0) && (!f.Calico || !cilium)
}

// Text puts the name of the node in a text of the fault.
func Text(text, node string) string { return strings.ReplaceAll(text, "{{node}}", node) }
