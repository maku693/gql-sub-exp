package entity

import "github.com/google/uuid"

func NewID[T ~string]() (T, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return T(""), err
	}
	return T(id.String()), nil
}
