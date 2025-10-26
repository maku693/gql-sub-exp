package model

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/google/uuid"
	"github.com/maku693/gql-sub/backend/internal/entity"
)

type ID struct {
	ModelName string
	RawID     uuid.UUID
}

func (id *ID) UnmarshalGQL(v any) error {
	encoded, ok := v.(string)
	if !ok {
		return fmt.Errorf("ID must be a string")
	}

	data, err := base64.URLEncoding.DecodeString(encoded)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}

	modelName, rawID, found := bytes.Cut(data, []byte(":"))
	if !found {
		return fmt.Errorf("invalid ID format")
	}

	parsedID, err := uuid.FromBytes(rawID)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}

	id.ModelName = string(modelName)
	id.RawID = parsedID
	return nil
}

func (id ID) MarshalGQL(w io.Writer) {
	data := append([]byte(id.ModelName+":"), id.RawID[:]...)
	encoded := base64.URLEncoding.EncodeToString(data)
	io.WriteString(w, `"`+encoded+`"`)
}

func NewIDFromEntity(id any) ID {
	switch id := id.(type) {
	case entity.TaskID:
		return ID{
			ModelName: "Task",
			RawID:     id.UUID,
		}
	}
	panic("unknown entity ID type")
}
