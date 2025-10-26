package usecase

import (
	"testing"
	"testing/synctest"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/maku693/gql-sub/backend/internal/entity"
	"github.com/maku693/gql-sub/backend/internal/repository/repository_mock"
	"go.uber.org/mock/gomock"
)

func TestCreateTaskUseCase(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctrl := gomock.NewController(t)
		taskRepository := repository_mock.NewMockTaskRepository(ctrl)
		taskPubSubRepository := repository_mock.NewMockTaskPubSubRepository(ctrl)

		newTaskID := uuid.New()
		wantNewTask := entity.NewTask(newTaskID, "Test Task")
		taskRepository.EXPECT().
			CreateTask(gomock.Any(), wantNewTask).
			Return(nil)
		taskPubSubRepository.EXPECT().
			PublishCreatedTask(gomock.Any(), wantNewTask).
			Return(nil)

		createTaskUseCase := NewCreateTaskUseCase(
			taskRepository,
			taskPubSubRepository,
			func() (uuid.UUID, error) { return newTaskID, nil },
		)
		task, err := createTaskUseCase(t.Context(), &CreateTaskInput{
			Title: "Test Task",
		})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if diff := cmp.Diff(wantNewTask, task); diff != "" {
			t.Errorf("task mismatch (-want +got):\n%s", diff)
		}

		synctest.Wait() // ensure all goroutines complete
	})
}
