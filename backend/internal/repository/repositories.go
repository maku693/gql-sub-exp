//go:generate go tool mockgen -source=repositories.go -destination=./repository_mock/mock.go -package=repository_mock
package repository

import (
	"context"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/maku693/gql-sub/backend/internal/entity"
	"github.com/redis/go-redis/v9"
)

type TaskRepository interface {
	CreateTask(ctx context.Context, task *entity.Task) error
	ListTasks(ctx context.Context, first *int, after entity.TaskID, last *int, before entity.TaskID) (*entity.Page[*entity.Task], error)
	GetTaskByID(ctx context.Context, id entity.TaskID) (*entity.Task, error)
	UpdateTask(ctx context.Context, task *entity.Task) error
	DeleteTask(ctx context.Context, id entity.TaskID) error
}

type TaskPubSubRepository interface {
	PublishCreatedTask(ctx context.Context, task *entity.Task) error
	SubscribeToCreatedTaskID(ctx context.Context) <-chan entity.TaskID
	PublishUpdatedTask(ctx context.Context, task *entity.Task) error
	SubscribeToUpdatedTaskID(ctx context.Context) <-chan entity.TaskID
	PublishDeletedTask(ctx context.Context, taskID entity.TaskID) error
	SubscribeToDeletedTaskID(ctx context.Context) <-chan entity.TaskID
}

type Repositories struct {
	TaskRepository       TaskRepository
	TaskPubSubRepository TaskPubSubRepository
}

func NewRepositories(
	config *RepositoryConfig,
) *Repositories {
	db := sqlx.MustConnect("mysql", config.DatabaseDSN)
	// TODO: set connection pool settings
	rdb := redis.NewClient(&redis.Options{Addr: config.RedisAddr})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		panic(err)
	}
	return &Repositories{
		TaskRepository:       NewTaskRepository(db),
		TaskPubSubRepository: NewTaskPubSubRepository(rdb),
	}
}
