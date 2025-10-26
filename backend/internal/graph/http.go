package graph

import (
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/maku693/gql-sub/backend/internal/repository"
	"github.com/maku693/gql-sub/backend/internal/usecase"
	"github.com/vektah/gqlparser/v2/ast"
)

type QueryHandlerConfig struct {
	EnableIntrospection bool `env:"ENABLE_INTROSPECTION" envDefault:"false"`
}

func NewQueryHandler(
	config *QueryHandlerConfig,
	repositories *repository.Repositories,
	usecases *usecase.UseCases,
) http.Handler {
	resolvers := &Resolver{
		repositories: repositories,
		usecases:     usecases,
	}
	es := NewExecutableSchema(Config{Resolvers: resolvers})

	srv := handler.New(es)
	srv.AddTransport(transport.Websocket{})
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	if config.EnableIntrospection {
		srv.Use(extension.Introspection{})
	}
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	return srv
}
