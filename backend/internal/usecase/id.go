package usecase

import "github.com/google/uuid"

func newID[T ~string]() (T, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	return T(id.String()), nil
}

var _ newIDUseCase[string] = newID[string] // for type check
