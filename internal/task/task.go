// Package task reads the practice tasks.
package task

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Labs a task can start from.
const (
	LabEmpty   = "empty"   // two clean VMs with nothing installed
	LabCluster = "cluster" // a working cluster
)

// Exam is a certification that the tasks prepare for.
type Exam struct {
	// ID is the name of the folder, and of the exam on the website.
	ID    string `yaml:"-"`
	Name  string `yaml:"name"`
	Title string `yaml:"title"`
	// Pass is the percentage that passes the exam.
	Pass int `yaml:"pass"`
	// Experimental exams are at an early stage: nobody is reviewing their
	// tasks yet, so they can contain several mistakes.
	Experimental bool `yaml:"experimental"`
	// Domains of the curriculum and their weight in the exam.
	Domains map[string]int `yaml:"domains"`
	// Docs are the sites that the browser of the real exam can open.
	Docs []Doc `yaml:"docs"`
	// Offline is true when the real exam has no browser, only the manual pages
	// and the documents of the machine.
	Offline bool `yaml:"offline"`
	// place of each domain in exam.yaml, for the order of the tasks.
	place map[string]int
}

// Doc is a site with documentation.
type Doc struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

// Task is one exercise.
type Task struct {
	// ID is the name of the folder. It is unique across the exams, so the
	// commands need only the task.
	ID      string `yaml:"-"`
	Exam    *Exam  `yaml:"-"`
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
	// Also has the other exams that use the task, by id. The task stays in one
	// folder, and has one result.
	Also map[string]Place `yaml:"also"`

	// Shared marks the copy of a task that Load makes for an exam in Also.
	Shared bool `yaml:"-"`
	// Explanation is the text of solution.md.
	Explanation string `yaml:"-"`
}

// Place is where a task belongs in another exam.
type Place struct {
	Domain string   `yaml:"domain"`
	Topics []string `yaml:"topics"`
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

// Load reads and validates the tasks of every exam, sorted by exam, by domain
// in the order of exam.yaml, and then by id. A task that several exams use is
// there once for each of them, with the domain and the topics of that exam.
func Load(fsys fs.FS, nodes []string) ([]*Task, error) {
	files, err := fs.Glob(fsys, "*/*/task.yaml")
	if err != nil {
		return nil, err
	}
	var all []*Task
	exams, seen := map[string]*Exam{}, map[string]string{}
	exam := func(id string) (*Exam, error) {
		if exams[id] == nil {
			e, err := loadExam(fsys, id)
			if err != nil {
				return nil, fmt.Errorf("exam %s: %w", id, err)
			}
			exams[id] = e
		}
		return exams[id], nil
	}
	for _, file := range files {
		dir := path.Dir(file)
		folder, id := path.Dir(dir), path.Base(dir)
		home, err := exam(folder)
		if err != nil {
			return nil, err
		}
		if other := seen[id]; other != "" {
			return nil, fmt.Errorf("task %s: %s has a task with the same name", dir, other)
		}
		seen[id] = folder
		t, err := load(fsys, dir, home, nodes)
		if err != nil {
			return nil, fmt.Errorf("task %s: %w", dir, err)
		}
		all = append(all, t)
		for id, place := range t.Also {
			if id == folder {
				return nil, fmt.Errorf("task %s: also has its own exam", dir)
			}
			other, err := exam(id)
			if err != nil {
				return nil, fmt.Errorf("task %s: %w", dir, err)
			}
			shared := *t
			shared.Exam, shared.Domain, shared.Topics, shared.Shared = other, place.Domain, place.Topics, true
			if err := shared.validate(nodes); err != nil {
				return nil, fmt.Errorf("task %s, for the exam %s: %w", dir, id, err)
			}
			all = append(all, &shared)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Exam != all[j].Exam {
			return all[i].Exam.ID < all[j].Exam.ID
		}
		if all[i].Domain != all[j].Domain {
			return all[i].Exam.place[all[i].Domain] < all[j].Exam.place[all[j].Domain]
		}
		return all[i].ID < all[j].ID
	})
	return all, nil
}

// Exams reads every exam, sorted by id.
func Exams(fsys fs.FS) ([]*Exam, error) {
	files, err := fs.Glob(fsys, "*/exam.yaml")
	if err != nil {
		return nil, err
	}
	var all []*Exam
	for _, file := range files {
		e, err := loadExam(fsys, path.Dir(file))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		all = append(all, e)
	}
	return all, nil
}

// Find is the task with this id, as the given exam has it. If that exam does
// not have it, or is empty, it is the task of its own folder. The result is nil
// if there is no such task.
func Find(all []*Task, id, exam string) *Task {
	var home *Task
	for _, t := range all {
		if t.ID != id {
			continue
		}
		if t.Exam != nil && t.Exam.ID == exam {
			return t
		}
		if !t.Shared {
			home = t
		}
	}
	return home
}

// Of keeps the tasks of one exam.
func Of(all []*Task, exam string) ([]*Task, error) {
	var some []*Task
	var names []string
	for _, t := range all {
		if t.Exam.ID == exam {
			some = append(some, t)
		}
		if n := len(names); n == 0 || names[n-1] != t.Exam.ID {
			names = append(names, t.Exam.ID)
		}
	}
	if len(some) == 0 {
		return nil, fmt.Errorf("there are no tasks for %q, only for %s", exam, strings.Join(names, ", "))
	}
	return some, nil
}

// decode reads a YAML file and refuses the fields it does not know.
func decode(fsys fs.FS, file string, to any) error {
	raw, err := fs.ReadFile(fsys, file)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	return dec.Decode(to)
}

func loadExam(fsys fs.FS, id string) (*Exam, error) {
	e := &Exam{ID: id}
	if err := decode(fsys, path.Join(id, "exam.yaml"), e); err != nil {
		return nil, err
	}
	// A map loses the order of the file, so read the names again as a list.
	var raw struct {
		Domains yaml.Node `yaml:"domains"`
	}
	body, err := fs.ReadFile(fsys, path.Join(id, "exam.yaml"))
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	e.place = map[string]int{}
	for i := 0; i < len(raw.Domains.Content); i += 2 {
		e.place[raw.Domains.Content[i].Value] = i
	}
	total := 0
	for _, weight := range e.Domains {
		total += weight
	}
	switch {
	case e.Name == "" || e.Title == "":
		return nil, fmt.Errorf("name and title are required")
	case e.Pass <= 0 || e.Pass > 100:
		return nil, fmt.Errorf("pass must be a percentage, not %d", e.Pass)
	case total != 100:
		return nil, fmt.Errorf("the weights of the domains add up to %d, not 100", total)
	}
	if e.Offline && len(e.Docs) > 0 {
		return nil, fmt.Errorf("an exam with offline has no docs")
	}
	for _, d := range e.Docs {
		if d.Name == "" || !strings.HasPrefix(d.URL, "https://") {
			return nil, fmt.Errorf("each site in docs needs a name and an https url, not %q and %q", d.Name, d.URL)
		}
	}
	return e, nil
}

func load(fsys fs.FS, dir string, exam *Exam, nodes []string) (*Task, error) {
	t := &Task{ID: path.Base(dir), Exam: exam}
	if err := decode(fsys, path.Join(dir, "task.yaml"), t); err != nil {
		return nil, err
	}
	explanation, err := fs.ReadFile(fsys, path.Join(dir, "solution.md"))
	if err != nil {
		return nil, err
	}
	t.Explanation = string(explanation)
	for _, steps := range [][]Step{t.Setup, t.Solution} {
		for i := range steps {
			body, err := fs.ReadFile(fsys, path.Join(dir, steps[i].Script))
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
	case t.Exam.Domains[t.Domain] == 0:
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
