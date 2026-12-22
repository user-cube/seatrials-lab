package task

import (
	"math/rand/v2"
	"testing"

	"github.com/user-cube/seatrials-lab/tasks"
)

func TestDrawFollowsTheWeights(t *testing.T) {
	all, err := Load(tasks.FS, []string{"cka-cp", "cka-w1"})
	if err != nil {
		t.Fatal(err)
	}
	if all, err = Of(all, "cka"); err != nil {
		t.Fatal(err)
	}
	some := ForExam(all)
	if len(some) >= len(all) {
		t.Error("the long tasks are still there")
	}
	orders := map[string]bool{}
	for seed := range uint64(200) {
		drawn := Draw(some, 10, rand.New(rand.NewPCG(seed, 0)))
		count, seen, order := map[string]int{}, map[string]bool{}, ""
		for _, d := range drawn {
			if seen[d.ID] || d.Minutes > longest {
				t.Fatalf("%s is there twice, or is too long", d.ID)
			}
			seen[d.ID] = true
			count[d.Domain]++
			order += d.ID + " "
		}
		orders[order] = true
		if len(drawn) != 10 {
			t.Fatalf("got %d tasks", len(drawn))
		}
		for d, weight := range all[0].Exam.Domains {
			if got := count[d] * 10; got < weight-5 || got > weight+5 {
				t.Errorf("%s has a weight of %d%%, and %d of 10 tasks", d, weight, count[d])
			}
		}
	}
	if len(orders) < 190 {
		t.Errorf("only %d different exams in 200", len(orders))
	}
	if got := Draw(some, 100, rand.New(rand.NewPCG(1, 1))); len(got) != len(some) {
		t.Errorf("got %d of %d tasks", len(got), len(some))
	}
}
