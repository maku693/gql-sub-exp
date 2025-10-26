package entity

import (
	"github.com/google/uuid"
)

type TaskID struct{ uuid.UUID }

func NewTaskID(id uuid.UUID) TaskID {
	return TaskID{UUID: id}
}

type Task struct {
	ID    TaskID
	Title string
	Done  bool
}

func NewTask(
	id uuid.UUID,
	title string,
) *Task {
	return &Task{
		ID:    TaskID{UUID: id},
		Title: title,
		Done:  false,
	}
}
