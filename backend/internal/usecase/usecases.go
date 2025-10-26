//go:generate go tool mockgen -source=usecases.go -destination=./usecase_mock/mock.go -package=usecase_mock
package usecase

import (
	"context"

	"github.com/maku693/gql-sub/backend/internal/entity"
	"github.com/maku693/gql-sub/backend/internal/repository"
)

type newIDUseCase[T ~string] func() (T, error)

type CreateTaskUseCase func(ctx context.Context, input *CreateTaskInput) (*entity.Task, error)
type UpdateTaskUseCase func(ctx context.Context, input *UpdateTaskInput) (*entity.Task, error)

type UseCases struct {
	CreateTask CreateTaskUseCase
	UpdateTask UpdateTaskUseCase
}

func NewUseCases(repositories *repository.Repositories) *UseCases {
	return &UseCases{
		CreateTask: NewCreateTaskUseCase(
			repositories.TaskRepository,
			repositories.TaskPubSubRepository,
			newID[entity.TaskID],
		),
		UpdateTask: NewUpdateTaskUseCase(
			repositories.TaskRepository,
			repositories.TaskPubSubRepository,
		),
	}
}
