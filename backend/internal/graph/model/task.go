package model

import (
	"github.com/maku693/gql-sub/backend/internal/entity"
)

func NewTaskFromEntity(t *entity.Task) *Task {
	return &Task{
		ID:    NewIDFromEntity(t.ID),
		Title: t.Title,
		Done:  t.Done,
	}
}

type TaskConnection = Connection[*Task]
type TaskEdge = Edge[*Task]
