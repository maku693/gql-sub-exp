package usecase

import (
	"testing"
	"testing/synctest"

	"github.com/google/go-cmp/cmp"
	"github.com/maku693/gql-sub/backend/internal/entity"
	"github.com/maku693/gql-sub/backend/internal/repository/repository_mock"
	"go.uber.org/mock/gomock"
)

func TestUpdateTaskUseCase(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctrl := gomock.NewController(t)
		taskRepository := repository_mock.NewMockTaskRepository(ctrl)
		taskPubSubRepository := repository_mock.NewMockTaskPubSubRepository(ctrl)

		existingTask := &entity.Task{
			ID:    "task-1",
			Title: "Old Title",
			Done:  false,
		}
		updatedTitle := "New Title"
		updatedDone := true

		taskRepository.EXPECT().
			GetTaskByID(gomock.Any(), entity.TaskID("task-1")).
			Return(existingTask, nil)
		taskRepository.EXPECT().
			UpdateTask(gomock.Any(), gomock.AssignableToTypeOf(&entity.Task{})).
			Return(nil)
		taskPubSubRepository.EXPECT().
			PublishUpdatedTask(gomock.Any(), gomock.AssignableToTypeOf(&entity.Task{})).
			Return(nil)

		updateTaskUseCase := NewUpdateTaskUseCase(
			taskRepository,
			taskPubSubRepository,
		)
		task, err := updateTaskUseCase(t.Context(), &UpdateTaskInput{
			ID:    "task-1",
			Title: &updatedTitle,
			Done:  &updatedDone,
		})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		wantUpdatedTask := &entity.Task{
			ID:    "task-1",
			Title: "New Title",
			Done:  true,
		}
		if diff := cmp.Diff(wantUpdatedTask, task); diff != "" {
			t.Errorf("task mismatch (-want +got):\n%s", diff)
		}

		synctest.Wait() // ensure all goroutines complete
	})
}
