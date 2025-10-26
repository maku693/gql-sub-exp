package repository

import (
	"errors"

	"github.com/maku693/gql-sub/backend/internal/entity"
)

type paginationDirection int

const (
	_ paginationDirection = iota
	paginationDirectionForward
	paginationDirectionBackward
)

func normalizePaginationArgs(first *int, last *int, pageSizeMax int) (direction paginationDirection, pageSize int, err error) {
	if first != nil && last != nil {
		return 0, 0, errors.New("cannot use both first and last")
	}
	if first != nil {
		*first = min(*first, pageSizeMax)
		return paginationDirectionForward, *first, nil
	}
	if last != nil {
		*last = min(*last, pageSizeMax)
		return paginationDirectionBackward, *last, nil
	}
	return 0, 0, errors.New("either first or last must be provided")
}

type toEntitier[Entity any] interface {
	ToEntity() Entity
}

func toEntities[Entity any, Row toEntitier[Entity]](rows []Row) []Entity {
	entities := make([]Entity, len(rows))
	for i, row := range rows {
		entities[i] = row.ToEntity()
	}
	return entities
}

func buildPage[Entity any, Row toEntitier[Entity]](
	direction paginationDirection,
	pageSize int,
	rows []Row,
) *entity.Page[Entity] {
	pageLen := min(len(rows), pageSize)
	var pageRows []Row
	if direction == paginationDirectionForward {
		pageRows = rows[:pageLen]
	}
	if direction == paginationDirectionBackward {
		pageRows = rows[len(rows)-pageLen:]
	}
	var hasNext, hasPrevious bool
	if direction == paginationDirectionForward {
		hasNext = len(rows) > pageSize
	}
	if direction == paginationDirectionBackward {
		hasPrevious = len(rows) > pageSize
	}
	return &entity.Page[Entity]{
		Entities:    toEntities(pageRows),
		HasNext:     hasNext,
		HasPrevious: hasPrevious,
	}
}
