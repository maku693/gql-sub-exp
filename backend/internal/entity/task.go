package entity

type TaskID string

func NewTaskIDFromCursorString(cursor *string) *TaskID {
	return (*TaskID)(cursor)
}

func (id TaskID) CursorString() string {
	return string(id)
}

type Task struct {
	ID    TaskID
	Title string
	Done  bool
}

func NewTask(
	id TaskID,
	title string,
) *Task {
	return &Task{
		ID:    id,
		Title: title,
		Done:  false,
	}
}
