package task_test

import (
	"os/exec"
	"slices"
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
		if len(x.Exam.Docs) == 0 && !x.Exam.Offline {
			t.Errorf("%s: exam.yaml does not say what the exam can open", x.Exam.ID)
		}
		// The reader always knows where to work, as in the exam.
		if !strings.HasPrefix(x.Statement, "## Node") || !strings.Contains(x.Statement, "seatrials ssh ") {
			t.Errorf("%s: the statement does not start with the node to work on", x.ID)
		}
		if !slices.ContainsFunc(lab.Nodes, func(n string) bool { return strings.Contains(x.Explanation, "`"+n+"`") }) {
			t.Errorf("%s: the solution does not say on which node to run the commands", x.ID)
		}
		if strings.Contains(x.Statement+x.Explanation, "seatrials env") {
			t.Errorf("%s: kubectl runs on the nodes, not on the computer of the user", x.ID)
		}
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
	const exam = "name: A\ntitle: An exam\npass: 66\ndomains: {Storage: 40, Networking: 60}\n"
	cases := map[string]struct{ old, new, want string }{
		"good":           {"", "", ""},
		"unknown field":  {"title: A", "title: A\ntypo: 1", "typo"},
		"unknown domain": {"domain: Storage", "domain: Cooking", "unknown domain"},
		"unknown lab":    {"lab: cluster", "lab: moon", "lab must be"},
		"unknown node":   {"nodes: [n1]", "nodes: [n2]", "unknown node"},
		"missing script": {"fix.sh", "none.sh", "none.sh"},
		"no points":      {"points: 1", "points: 0", "needs a name"},
		"no topics":      {"topics: [storage]", "topics: []", "topic"},
		"bad weights":    {"Storage: 40", "Storage: 30", "add up to 90"},
		"bad pass":       {"pass: 66", "pass: 660", "percentage"},
		"bad site":       {"pass: 66", "pass: 66\ndocs: [{name: Helm, url: helm.sh}]", "https url"},
		"exam no name":   {"name: A\n", "", "name and title"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			fsys := fstest.MapFS{
				"x/exam.yaml":     {Data: []byte(strings.Replace(exam, c.old, c.new, 1))},
				"x/a/task.yaml":   {Data: []byte(strings.Replace(good, c.old, c.new, 1))},
				"x/a/fix.sh":      {Data: []byte("true")},
				"x/a/solution.md": {Data: []byte("text")},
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

// folder has one task for each "exam/task" in ids.
func folder(ids ...string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for _, id := range ids {
		exam, _, _ := strings.Cut(id, "/")
		fsys[exam+"/exam.yaml"] = &fstest.MapFile{Data: []byte("name: " + exam + "\ntitle: T\npass: 66\ndomains: {Storage: 100}\n")}
		fsys[id+"/fix.sh"] = &fstest.MapFile{Data: []byte("true")}
		fsys[id+"/solution.md"] = &fstest.MapFile{Data: []byte("text")}
		fsys[id+"/task.yaml"] = &fstest.MapFile{Data: []byte(`
title: A
domain: Storage
minutes: 5
lab: cluster
topics: [storage]
statement: Do it
solution: [{nodes: [n1], script: fix.sh}]
checks: [{name: C, points: 1, node: n1, expected: x, run: "true"}]
`)}
	}
	return fsys
}

func TestSeveralExams(t *testing.T) {
	all, err := task.Load(folder("two/a", "one/c", "one/b"), []string{"n1"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, x := range all {
		got = append(got, x.Exam.ID+"/"+x.ID)
	}
	if s := strings.Join(got, " "); s != "one/b one/c two/a" {
		t.Errorf("the order is %s", s)
	}
	exams, err := task.Exams(folder("two/a", "one/c"))
	if err != nil || len(exams) != 2 || exams[0].ID != "one" || exams[1].ID != "two" {
		t.Errorf("got %v, %v, want the exams one and two", exams, err)
	}
	some, err := task.Of(all, "two")
	if err != nil || len(some) != 1 || some[0].ID != "a" {
		t.Errorf("got %v, %v, want only the task a", some, err)
	}
	if _, err := task.Of(all, "three"); err == nil || !strings.Contains(err.Error(), "one, two") {
		t.Errorf("got %v, want an error that names the exams", err)
	}
	if _, err := task.Load(folder("one/a", "two/a"), []string{"n1"}); err == nil || !strings.Contains(err.Error(), "same name") {
		t.Errorf("got %v, want an error for two tasks with the same name", err)
	}
}

func TestDomainsKeepTheOrderOfTheExam(t *testing.T) {
	fsys := folder("one/a", "one/b", "one/c")
	fsys["one/exam.yaml"].Data = []byte("name: A\ntitle: T\npass: 66\ndomains:\n  Storage: 40\n  Networking: 60\n")
	fsys["one/a/task.yaml"].Data = []byte(strings.Replace(string(fsys["one/a/task.yaml"].Data), "domain: Storage", "domain: Networking", 1))
	all, err := task.Load(fsys, []string{"n1"})
	if err != nil {
		t.Fatal(err)
	}
	if got := all[0].ID + all[1].ID + all[2].ID; got != "bca" {
		t.Errorf("the order is %s, want bca: Storage is first in the file", got)
	}
}

func TestTaskOfSeveralExams(t *testing.T) {
	share := func(also string) fstest.MapFS {
		fsys := folder("two/a", "two/b", "one/c")
		fsys["one/exam.yaml"].Data = []byte("name: One\ntitle: T\npass: 66\ndomains: {Networking: 100}\n")
		fsys["one/c/task.yaml"].Data = []byte(strings.Replace(string(fsys["one/c/task.yaml"].Data), "domain: Storage", "domain: Networking", 1))
		fsys["two/a/task.yaml"].Data = append(fsys["two/a/task.yaml"].Data, also...)
		return fsys
	}
	all, err := task.Load(share("also: {one: {domain: Networking, topics: [routes]}}\n"), []string{"n1"})
	if err != nil {
		t.Fatal(err)
	}
	some, err := task.Of(all, "one")
	if err != nil || len(some) != 2 || some[0].ID != "a" || some[0].Domain != "Networking" || some[0].Topics[0] != "routes" || some[0].Exam.ID != "one" {
		t.Errorf("got %v, %v, want the task a as the exam one has it", some, err)
	}
	if some, err = task.Of(all, "two"); err != nil || len(some) != 2 || some[0].Domain != "Storage" || some[0].Topics[0] != "storage" {
		t.Errorf("got %v, %v, want the tasks of two as they were", some, err)
	}
	// Without an exam, or with one that does not have the task, it is its own.
	for exam, want := range map[string]string{"": "two", "one": "one", "two": "two", "three": "two"} {
		if x := task.Find(all, "a", exam); x == nil || x.Exam.ID != want {
			t.Errorf("for the exam %q: got %v, want the task of %s", exam, x, want)
		}
	}
	if x := task.Find(all, "z", "one"); x != nil {
		t.Errorf("got %v, want no task", x)
	}
	for also, want := range map[string]string{
		"also: {one: {domain: Cooking, topics: [routes]}}\n": "unknown domain",
		"also: {one: {domain: Networking}}\n":                "topic",
		"also: {three: {domain: Storage, topics: [x]}}\n":    "exam three",
		"also: {two: {domain: Storage, topics: [x]}}\n":      "its own exam",
	} {
		if _, err := task.Load(share(also), []string{"n1"}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want an error with %q", also, err, want)
		}
	}
}
