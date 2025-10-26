package repository

import (
	"context"
	"fmt"

	"github.com/maku693/gql-sub/backend/internal/entity"
	"github.com/redis/go-redis/v9"
)

const (
	taskCreatedChannel = "taskCreated"
	taskUpdatedChannel = "taskUpdated"
)

type taskPubSubRepository struct {
	rdb *redis.Client
}

func NewTaskPubSubRepository(rdb *redis.Client) TaskPubSubRepository {
	return &taskPubSubRepository{rdb: rdb}
}

func (r *taskPubSubRepository) PublishCreatedTask(ctx context.Context, task *entity.Task) error {
	if err := r.rdb.Publish(ctx, taskCreatedChannel, string(task.ID)).Err(); err != nil {
		return fmt.Errorf("failed to publish created task: %w", err)
	}
	return nil
}

func (r *taskPubSubRepository) SubscribeToCreatedTaskID(ctx context.Context) <-chan entity.TaskID {
	ch := make(chan entity.TaskID)
	rec := r.rdb.Subscribe(ctx, taskCreatedChannel)
	go func() {
		defer close(ch)
		defer rec.Close()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-rec.Channel():
				if !ok {
					return
				}
				ch <- entity.TaskID(msg.Payload)
			}
		}
	}()
	return ch
}

func (r *taskPubSubRepository) PublishUpdatedTask(ctx context.Context, task *entity.Task) error {
	if err := r.rdb.Publish(ctx, taskUpdatedChannel, string(task.ID)).Err(); err != nil {
		return fmt.Errorf("failed to publish updated task: %w", err)
	}
	return nil
}

func (r *taskPubSubRepository) SubscribeToUpdatedTaskID(ctx context.Context) <-chan entity.TaskID {
	ch := make(chan entity.TaskID)
	rec := r.rdb.Subscribe(ctx, taskUpdatedChannel)
	go func() {
		defer close(ch)
		defer rec.Close()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-rec.Channel():
				if !ok {
					return
				}
				ch <- entity.TaskID(msg.Payload)
			}
		}
	}()
	return ch
}
