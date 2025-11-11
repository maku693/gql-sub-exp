package graph

import (
	"net/http"
	"slices"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/gorilla/websocket"
	"github.com/maku693/gql-sub/backend/internal/repository"
	"github.com/maku693/gql-sub/backend/internal/usecase"
	"github.com/vektah/gqlparser/v2/ast"
)

type QueryHandlerConfig struct {
	AllowedOrigins      []string `env:"ALLOWED_ORIGINS"`
	EnableIntrospection bool     `env:"ENABLE_INTROSPECTION" envDefault:"false"`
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
	srv.AddTransport(transport.Websocket{
		KeepAlivePingInterval: 10 * time.Second,
		Upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				if origin == "" || origin == r.Header.Get("Host") {
					return true
				}
				return slices.Contains(config.AllowedOrigins, origin)
			},
		},
	})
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
