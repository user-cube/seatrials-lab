package task_test

import (
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/tasks"
)

func TestTasksAreValid(t *testing.T) {
	all, err := task.Load(tasks.FS, lab.Nodes)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) == 0 {
		t.Fatal("no tasks")
	}
	for _, x := range all {
		scripts := map[string]string{}
		for _, s := range append(append([]task.Step{}, x.Setup...), x.Solution...) {
			scripts[s.Script] = s.Body
		}
		for _, c := range x.Checks {
			scripts[c.Name] = c.Run
		}
		for name, body := range scripts {
			cmd := exec.Command("bash", "-n")
			cmd.Stdin = strings.NewReader(body)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%s: %s: %v\n%s", x.ID, name, err, out)
			}
		}
	}
}

func TestDomainWeightsAddUpTo100(t *testing.T) {
	total := 0
	for _, w := range task.Domains {
		total += w
	}
	if total != 100 {
		t.Errorf("total is %d", total)
	}
}

func TestLoadRefusesBadTasks(t *testing.T) {
	const good = `
title: A
domain: Storage
minutes: 5
lab: cluster
topics: [storage]
statement: Do it
solution: [{nodes: [n1], script: fix.sh}]
checks: [{name: C, points: 1, node: n1, expected: x, run: "true"}]
`
	cases := map[string]struct{ old, new, want string }{
		"good":           {"", "", ""},
		"unknown field":  {"title: A", "title: A\ntypo: 1", "typo"},
		"unknown domain": {"Storage", "Cooking", "unknown domain"},
		"unknown lab":    {"lab: cluster", "lab: moon", "lab must be"},
		"unknown node":   {"nodes: [n1]", "nodes: [n2]", "unknown node"},
		"missing script": {"fix.sh", "none.sh", "none.sh"},
		"no points":      {"points: 1", "points: 0", "needs a name"},
		"no topics":      {"topics: [storage]", "topics: []", "topic"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			fsys := fstest.MapFS{
				"a/task.yaml":   {Data: []byte(strings.Replace(good, c.old, c.new, 1))},
				"a/fix.sh":      {Data: []byte("true")},
				"a/solution.md": {Data: []byte("text")},
			}
			_, err := task.Load(fsys, []string{"n1"})
			if c.want == "" && err != nil {
				t.Fatal(err)
			}
			if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Fatalf("got %v, want an error with %q", err, c.want)
			}
		})
	}
}
