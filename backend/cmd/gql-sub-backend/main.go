package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/cors"

	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/caarlos0/env/v11"
	"github.com/maku693/gql-sub/backend/internal/graph"
	"github.com/maku693/gql-sub/backend/internal/repository"
	"github.com/maku693/gql-sub/backend/internal/usecase"
)

type Config struct {
	UseDevelopmentLogger    bool     `env:"USE_DEVELOPMENT_LOGGER" envDefault:"false"`
	Port                    string   `env:"PORT" envDefault:"8080"`
	EnableGraphQLPlayground bool     `env:"ENABLE_GRAPHQL_PLAYGROUND" envDefault:"false"`
	AllowedOrigins          []string `env:"ALLOWED_ORIGINS"`
	repository.RepositoryConfig
	graph.QueryHandlerConfig
}

func main() {
	config := env.Must(env.ParseAs[Config]())

	if config.UseDevelopmentLogger {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	} else {
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	}
	slog.Debug("configuration loaded", slog.Any("config", config))

	repositories := repository.NewRepositories(&config.RepositoryConfig)
	usecases := usecase.NewUseCases(repositories)

	srv := &http.Server{Addr: ":" + config.Port} // Use http.DefaultServerMux
	cors := cors.New(cors.Options{
		AllowedOrigins: config.AllowedOrigins,
	})
	http.Handle("/graphql", cors.Handler(
		graph.NewQueryHandler(&config.QueryHandlerConfig, repositories, usecases),
	))
	if config.EnableGraphQLPlayground {
		http.Handle("/{$}", playground.Handler("GraphQL playground", "/graphql"))
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		slog.Info("shutting down server...")
		if err := srv.Shutdown(context.Background()); err != nil {
			slog.Error("error shutting down server", slog.Any("err", err))
		}
	}()

	slog.Info(fmt.Sprintf("start listening at http://localhost:%s/graphql", config.Port))
	if err := srv.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			slog.Info("server stopped")
			return
		}
		slog.Error("error starting server", slog.Any("err", err))
	}
}
