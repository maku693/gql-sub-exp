package model

import (
	"encoding/base64"
	"fmt"
	"io"
	"strings"

	"github.com/maku693/gql-sub/backend/internal/entity"
)

type ID struct {
	ModelName string
	RawID     string
}

func (id *ID) UnmarshalGQL(v any) error {
	str, ok := v.(string)
	if !ok {
		return fmt.Errorf("ID must be a string")
	}

	decoded, err := base64.URLEncoding.DecodeString(str)
	if err != nil {
		return fmt.Errorf("invalid ID format")
	}

	modelName, rawID, found := strings.Cut(string(decoded), ":")
	if !found {
		return fmt.Errorf("invalid ID format")
	}

	id.ModelName = modelName
	id.RawID = rawID
	return nil
}

func (id ID) MarshalGQL(w io.Writer) {
	decoded := id.ModelName + ":" + id.RawID
	encoded := base64.URLEncoding.EncodeToString([]byte(decoded))
	io.WriteString(w, `"`+encoded+`"`)
}

func NewIDFromEntity(id any) ID {
	switch id := id.(type) {
	case entity.TaskID:
		return ID{
			ModelName: "Task",
			RawID:     string(id),
		}
	}
	panic("unknown entity ID type")
}
