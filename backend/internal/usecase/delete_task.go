package usecase

import (
	"context"
	"log/slog"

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
		go func() {
			if err := taskPubSubRepository.PublishDeletedTask(context.WithoutCancel(ctx), input.ID); err != nil {
				slog.Error("failed to publish deleted task", slog.Any("err", err), slog.Any("taskID", input.ID))
			}
		}()
		return input.ID, nil
	}
}
