package usecase

import (
	"context"
	"log/slog"

	"github.com/maku693/gql-sub/backend/internal/entity"
	"github.com/maku693/gql-sub/backend/internal/repository"
)

type UpdateTaskInput struct {
	ID    entity.TaskID
	Title *string
	Done  *bool
}

func NewUpdateTaskUseCase(
	taskRepository repository.TaskRepository,
	taskPubSubRepository repository.TaskPubSubRepository,
) UpdateTaskUseCase {
	return func(ctx context.Context, input *UpdateTaskInput) (*entity.Task, error) {
		task, err := taskRepository.GetTaskByID(ctx, input.ID)
		if err != nil {
			return nil, err
		}
		if input.Title != nil {
			task.Title = *input.Title
		}
		if input.Done != nil {
			task.Done = *input.Done
		}
		if err := taskRepository.UpdateTask(ctx, task); err != nil {
			return nil, err
		}
		go func() {
			if err := taskPubSubRepository.PublishUpdatedTask(context.WithoutCancel(ctx), task); err != nil {
				slog.Error("failed to publish updated task", slog.Any("err", err), slog.Any("task.ID", task.ID))
			}
		}()
		return task, nil
	}
}
