package graph

import (
	"github.com/maku693/gql-sub/backend/internal/repository"
	"github.com/maku693/gql-sub/backend/internal/usecase"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	repositories *repository.Repositories
	usecases     *usecase.UseCases
}
