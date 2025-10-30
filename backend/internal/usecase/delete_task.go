package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/maku693/gql-sub/backend/internal/entity"
	"github.com/maku693/gql-sub/backend/internal/repository"
)

type DeleteTaskInput struct {
	ID entity.TaskID
}

func NewDeleteTaskUseCase(
	taskRepository repository.TaskRepository,
	taskPubSubRepository repository.TaskPubSubRepository,
) DeleteTaskUseCase {
	return func(ctx context.Context, input *DeleteTaskInput) (entity.TaskID, error) {
		if err := taskRepository.DeleteTask(ctx, input.ID); err != nil {
			return entity.NewTaskID(uuid.Nil), err
		}
		// TODO: Publish task deleted event
		return input.ID, nil
	}
}
