package export

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/user-cube/seatrials-lab/internal/lab"
	"github.com/user-cube/seatrials-lab/internal/task"
	"github.com/user-cube/seatrials-lab/tasks"
)

func TestWrite(t *testing.T) {
	all, err := task.Load(tasks.FS, lab.Nodes)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := Write(&b, all); err != nil {
		t.Fatal(err)
	}
	var got file
	if err := json.Unmarshal(b.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Tasks) != len(all) {
		t.Errorf("%d tasks, want %d", len(got.Tasks), len(all))
	}
	for _, x := range got.Tasks {
		if x.Statement == "" || x.Points == 0 || len(x.Checks) == 0 {
			t.Errorf("%s is not complete", x.ID)
		}
		if strings.Contains(x.Solution, "<h1") || strings.Contains(x.Solution, "<h2") || !strings.Contains(x.Solution, "<h3") {
			t.Errorf("%s: wrong heading levels in the solution", x.ID)
		}
		if strings.Contains(x.Solution, "raw HTML omitted") {
			t.Errorf("%s: a placeholder in the solution was read as HTML", x.ID)
		}
	}
}
