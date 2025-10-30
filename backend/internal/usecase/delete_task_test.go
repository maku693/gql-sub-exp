package usecase

import (
	"testing"
	"testing/synctest"

	"github.com/google/uuid"
	"github.com/maku693/gql-sub/backend/internal/entity"
	"github.com/maku693/gql-sub/backend/internal/repository/repository_mock"
	"go.uber.org/mock/gomock"
)

func TestDeleteTaskUsecase(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctrl := gomock.NewController(t)
		taskRepository := repository_mock.NewMockTaskRepository(ctrl)
		taskPubSubRepository := repository_mock.NewMockTaskPubSubRepository(ctrl)
		usecase := NewDeleteTaskUseCase(taskRepository, taskPubSubRepository)

		taskID := entity.NewTaskID(uuid.New())
		taskRepository.
			EXPECT().
			DeleteTask(gomock.Any(), taskID).
			Return(nil)
		taskPubSubRepository.EXPECT().
			PublishDeletedTask(gomock.Any(), taskID).
			Return(nil)

		deletedID, err := usecase(t.Context(), &DeleteTaskInput{
			ID: taskID,
		})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if deletedID != taskID {
			t.Errorf("deleted ID mismatch: got %v, want %v", deletedID, taskID)
		}

		synctest.Wait() // ensure all goroutines complete
	})
}
