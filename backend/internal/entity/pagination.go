package entity

type Page[T any] struct {
	Entities    []T
	HasNext     bool
	HasPrevious bool
}

type Cursor interface {
	CursorString() string
}
