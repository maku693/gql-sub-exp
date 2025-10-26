package usecase

import (
	"context"
	"errors"
	"log/slog"

	"github.com/maku693/gql-sub/backend/internal/entity"
	"github.com/maku693/gql-sub/backend/internal/repository"
)

type CreateTaskInput struct {
	Title string
}

func NewCreateTaskUseCase(
	taskRepository repository.TaskRepository,
	taskPubSubRepository repository.TaskPubSubRepository,
	newTaskID newIDUseCase[entity.TaskID],
) CreateTaskUseCase {
	return func(ctx context.Context, input *CreateTaskInput) (*entity.Task, error) {
		id, err := newTaskID()
		if err != nil {
			return nil, err
		}
		if len(input.Title) == 0 {
			return nil, errors.New("task title must be provided")
		}
		task := entity.NewTask(id, input.Title)
		if err := taskRepository.CreateTask(ctx, task); err != nil {
			return nil, err
		}
		go func() {
			if err := taskPubSubRepository.PublishCreatedTask(context.WithoutCancel(ctx), task); err != nil {
				slog.Error("failed to publish created task", slog.Any("err", err), slog.Any("task.ID", task.ID))
			}
		}()
		return task, nil
	}
}
