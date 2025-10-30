package repository

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/maku693/gql-sub/backend/internal/entity"
	"github.com/redis/go-redis/v9"
)

const (
	taskCreatedChannel = "taskCreated"
	taskUpdatedChannel = "taskUpdated"
	taskDeletedChannel = "taskDeleted"
)

type taskPubSubRepository struct {
	rdb *redis.Client
}

func NewTaskPubSubRepository(rdb *redis.Client) TaskPubSubRepository {
	return &taskPubSubRepository{rdb: rdb}
}

func (r *taskPubSubRepository) PublishCreatedTask(ctx context.Context, task *entity.Task) error {
	if err := r.rdb.Publish(ctx, taskCreatedChannel, task.ID.UUID.String()).Err(); err != nil {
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
				id, err := uuid.Parse(msg.Payload)
				if err != nil {
					slog.Error("failed to parse task ID", slog.Any("err", err), slog.Any("msg", msg))
					continue
				}
				ch <- entity.NewTaskID(id)
			}
		}
	}()
	return ch
}

func (r *taskPubSubRepository) PublishUpdatedTask(ctx context.Context, task *entity.Task) error {
	if err := r.rdb.Publish(ctx, taskUpdatedChannel, task.ID.UUID.String()).Err(); err != nil {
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
				id, err := uuid.Parse(msg.Payload)
				if err != nil {
					slog.Error("failed to parse task ID", slog.Any("err", err), slog.Any("msg", msg))
					continue
				}
				ch <- entity.NewTaskID(id)
			}
		}
	}()
	return ch
}

func (r *taskPubSubRepository) PublishDeletedTask(ctx context.Context, taskID entity.TaskID) error {
	if err := r.rdb.Publish(ctx, taskDeletedChannel, taskID.UUID.String()).Err(); err != nil {
		return fmt.Errorf("failed to publish deleted task: %w", err)
	}
	return nil
}

func (r *taskPubSubRepository) SubscribeToDeletedTaskID(ctx context.Context) <-chan entity.TaskID {
	ch := make(chan entity.TaskID)
	rec := r.rdb.Subscribe(ctx, taskDeletedChannel)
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
				id, err := uuid.Parse(msg.Payload)
				if err != nil {
					slog.Error("failed to parse task ID", slog.Any("err", err), slog.Any("msg", msg))
					continue
				}
				ch <- entity.NewTaskID(id)
			}
		}
	}()
	return ch
}
