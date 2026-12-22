// Package task reads the practice tasks.
package task

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"sort"

	"gopkg.in/yaml.v3"
)

// Labs a task can start from.
const (
	LabEmpty   = "empty"   // two clean VMs with nothing installed
	LabCluster = "cluster" // a working cluster
)

// Domains of the CKA curriculum and their weight in the exam.
var Domains = map[string]int{
	"Cluster Architecture, Installation and Configuration": 25,
	"Services and Networking":                              20,
	"Storage":                                              10,
	"Troubleshooting":                                      30,
	"Workloads and Scheduling":                             15,
}

// Task is one exercise.
type Task struct {
	ID      string `yaml:"-"`
	Title   string `yaml:"title"`
	Domain  string `yaml:"domain"`
	Minutes int    `yaml:"minutes"`
	Lab     string `yaml:"lab"`
	// Topics are the ids of the topics of the notes on the website that the task practises.
	Topics    []string `yaml:"topics"`
	Statement string   `yaml:"statement"`
	Setup     []Step   `yaml:"setup"`
	Solution  []Step   `yaml:"solution"`
	Checks    []Check  `yaml:"checks"`

	// Explanation is the text of solution.md.
	Explanation string `yaml:"-"`
}

// Step is a script that runs as root on one or more nodes.
type Step struct {
	Nodes  []string `yaml:"nodes"`
	Script string   `yaml:"script"`

	// Body is the content of the script file.
	Body string `yaml:"-"`
}

// Check looks at the result of the work, never at how it was done.
type Check struct {
	Name     string `yaml:"name"`
	Points   int    `yaml:"points"`
	Node     string `yaml:"node"`
	Expected string `yaml:"expected"`
	// Run is a bash script. It passes with exit code 0. Its last line of
	// output is shown as what was found.
	Run string `yaml:"run"`
}

// Points is the maximum score.
func (t *Task) Points() int {
	total := 0
	for _, c := range t.Checks {
		total += c.Points
	}
	return total
}

// Load reads and validates every task, sorted by domain and then by id.
func Load(fsys fs.FS, nodes []string) ([]*Task, error) {
	dirs, err := fs.Glob(fsys, "*/task.yaml")
	if err != nil {
		return nil, err
	}
	var all []*Task
	for _, file := range dirs {
		t, err := load(fsys, path.Dir(file), nodes)
		if err != nil {
			return nil, fmt.Errorf("task %s: %w", path.Dir(file), err)
		}
		all = append(all, t)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Domain != all[j].Domain {
			return all[i].Domain < all[j].Domain
		}
		return all[i].ID < all[j].ID
	})
	return all, nil
}

func load(fsys fs.FS, id string, nodes []string) (*Task, error) {
	raw, err := fs.ReadFile(fsys, path.Join(id, "task.yaml"))
	if err != nil {
		return nil, err
	}
	t := &Task{ID: id}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(t); err != nil {
		return nil, err
	}
	explanation, err := fs.ReadFile(fsys, path.Join(id, "solution.md"))
	if err != nil {
		return nil, err
	}
	t.Explanation = string(explanation)
	for _, steps := range [][]Step{t.Setup, t.Solution} {
		for i := range steps {
			body, err := fs.ReadFile(fsys, path.Join(id, steps[i].Script))
			if err != nil {
				return nil, err
			}
			steps[i].Body = string(body)
		}
	}
	return t, t.validate(nodes)
}

func (t *Task) validate(nodes []string) error {
	known := map[string]bool{}
	for _, n := range nodes {
		known[n] = true
	}
	switch {
	case t.Title == "" || t.Statement == "":
		return fmt.Errorf("title and statement are required")
	case Domains[t.Domain] == 0:
		return fmt.Errorf("unknown domain %q", t.Domain)
	case t.Minutes <= 0:
		return fmt.Errorf("minutes must be more than 0")
	case t.Lab != LabEmpty && t.Lab != LabCluster:
		return fmt.Errorf("lab must be %q or %q, not %q", LabEmpty, LabCluster, t.Lab)
	case len(t.Topics) == 0:
		return fmt.Errorf("at least one topic is required")
	case len(t.Solution) == 0 || len(t.Checks) == 0:
		return fmt.Errorf("at least one solution step and one check are required")
	}
	for _, steps := range [][]Step{t.Setup, t.Solution} {
		for _, s := range steps {
			if len(s.Nodes) == 0 {
				return fmt.Errorf("step %s has no nodes", s.Script)
			}
			for _, n := range s.Nodes {
				if !known[n] {
					return fmt.Errorf("step %s: unknown node %q", s.Script, n)
				}
			}
		}
	}
	for _, c := range t.Checks {
		if c.Name == "" || c.Points <= 0 || c.Run == "" || c.Expected == "" || !known[c.Node] {
			return fmt.Errorf("check %q needs a name, points, expected, run and a known node", c.Name)
		}
	}
	return nil
}
