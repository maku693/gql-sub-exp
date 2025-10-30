package repository

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/huandu/go-sqlbuilder"
	"github.com/jmoiron/sqlx"
	"github.com/maku693/gql-sub/backend/internal/entity"
)

const tableTask = "task"

type taskRow struct {
	ID        uuid.UUID `db:"id" fieldopt:"omitempty"`
	Title     string    `db:"title"`
	Done      bool      `db:"done"`
	CreatedAt time.Time `db:"created_at" fieldopt:"omitempty"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (row *taskRow) ToEntity() *entity.Task {
	return &entity.Task{
		ID:    entity.NewTaskID(row.ID),
		Title: row.Title,
		Done:  row.Done,
	}
}

func NewTaskRepository(db *sqlx.DB) TaskRepository {
	return &taskRepository{db: db}
}

type taskRepository struct {
	db *sqlx.DB
}

var taskStruct = sqlbuilder.NewStruct(new(taskRow))

func (r *taskRepository) CreateTask(ctx context.Context, task *entity.Task) error {
	row := &taskRow{
		ID:        task.ID.UUID,
		Title:     task.Title,
		Done:      task.Done,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	query, args := taskStruct.InsertInto(tableTask, row).Build()
	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}
	return nil
}

func (r *taskRepository) ListTasks(ctx context.Context, first *int, after entity.TaskID, last *int, before entity.TaskID) (*entity.Page[*entity.Task], error) {
	direction, pageSize, err := normalizePaginationArgs(first, last, 100)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}

	sb := taskStruct.SelectFrom(tableTask).Limit(pageSize + 1)
	switch direction {
	case paginationDirectionForward:
		sb.OrderByDesc("id")
	case paginationDirectionBackward:
		sb.OrderByAsc("id")
	}
	if after != entity.NewTaskID(uuid.Nil) {
		sb.Where(sb.LT("id", after.UUID))
	}
	if before != entity.NewTaskID(uuid.Nil) {
		sb.Where(sb.GT("id", before.UUID))
	}
	query, args := sb.Build()

	var rows []*taskRow
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}
	if direction == paginationDirectionBackward {
		slices.Reverse(rows)
	}

	return buildPage(direction, pageSize, rows), nil
}

func (r *taskRepository) GetTaskByID(ctx context.Context, id entity.TaskID) (*entity.Task, error) {
	var row taskRow
	sb := taskStruct.SelectFrom(tableTask)
	query, args := sb.Where(sb.EQ("id", id.UUID)).Limit(1).Build()
	if err := r.db.GetContext(ctx, &row, query, args...); err != nil {
		return nil, fmt.Errorf("failed to get task by id: %w", err)
	}
	return row.ToEntity(), nil
}

func (r *taskRepository) UpdateTask(ctx context.Context, task *entity.Task) error {
	row := &taskRow{
		Title:     task.Title,
		Done:      task.Done,
		UpdatedAt: time.Now(),
	}
	ub := taskStruct.Update(tableTask, row)
	query, args := ub.Where(ub.EQ("id", task.ID.UUID)).Build()
	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}
	return nil
}

func (r *taskRepository) DeleteTask(ctx context.Context, id entity.TaskID) error {
	db := taskStruct.DeleteFrom(tableTask)
	query, args := db.Where(db.EQ("id", id.UUID)).Build()
	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}
	return nil
}
