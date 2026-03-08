package task

import (
	"time"
)

type Task struct {
	Name      string
	CreatedAt time.Time
	Completed bool
}

func CreateTask(Name string) Task {
	return Task{
		Name:      Name,
		CreatedAt: time.Now(),
		Completed: false,
	}
}
