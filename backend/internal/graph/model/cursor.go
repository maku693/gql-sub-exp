package model

import (
	"encoding/base64"

	"github.com/google/uuid"
)

func NewUUIDFromCursorString(cursor *string) (uuid.UUID, error) {
	if cursor == nil {
		return uuid.Nil, nil
	}
	data, err := base64.RawURLEncoding.DecodeString(*cursor)
	if err != nil {
		return uuid.Nil, err
	}
	id, err := uuid.FromBytes(data)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func UUIDToCursorString(id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString(id[:])
}
