// Package tutorial has the first task that people do, to learn the tool. It is
// a task like the others, but outside of tasks/: it belongs to no exam, so it is
// in no list, mock exam or result, and the website does not get it.
package tutorial

import (
	"embed"
	"errors"

	"github.com/user-cube/seatrials-lab/internal/task"
)

// ID is the name of the task, and of the exam that it needs to be one.
const ID = "tutorial"

//go:embed tutorial/*
var files embed.FS

// Load reads the task of the tutorial.
func Load(nodes []string) (*task.Task, error) {
	all, err := task.Load(files, nodes)
	if err != nil {
		return nil, err
	}
	if len(all) != 1 || all[0].ID != ID {
		return nil, errors.New("the tutorial must have one task, with the name " + ID)
	}
	return all[0], nil
}

// Is says if this is the task of the tutorial.
func Is(t *task.Task) bool { return t != nil && t.Exam != nil && t.Exam.ID == ID }
