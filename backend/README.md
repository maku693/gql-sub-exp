# Backend

This directory contains the code for the backend server of GraphQL Subscription example application.

The backend server is implemented in Go.

## Development commands

### Start db servers

This application depends on MySQL and Redis. Start both db servers using Docker Compose.

```
docker compose up -d
```

### Apply db migration

This application uses sqldef for db schema management. You can apply schema of current code base by running the command below.

```
go tool mysqldef -h127.0.0.1 -P3306 -uroot -ppassword gql_sub < schema.sql
```

### Start backend server

Once the db servers launched and the schema is applied, finally you can launch the app.

```
go tool godotenv -f .env.development go run ./cmd/gql-sub-backend
```

### Extend GraphQL server

This project uses gqlgen to implement graphql server.

To extend the server, add one or change exsiting schema file (`.graphqls`), then run the command below.

```
cd internal/graph
go tool gqlgen
```

or, you can use `go generate` command for convenience.

```
go generate ./internal/graph
```

Now the model and/or resolver file is (re)generated, you can implement the new feature.

### Regenerate mocks

This project uses gomock for interface mocking.

The package `internal/repository` and `internal/usecase` includes interfaces to be mocked, and `internal/repository/repository_mock` and `internal/usecase/usecase_mock` includes mock implementation.

Run `go generate` to regenerate the mocks.

```
go generate ./internal/usecase
go generate ./internal/repository
```

### Run all of the code generation commands

You can run all of the code generation commands at once using the command below.

```
go generate ./...
```

This style of code generation takes time and can causes build failures, so we recommend to running the `go generate` command separately for each package you need.

## Directory Strucuture

```
.
├── cmd
│   └── gql-sub-backend
└── internal
    ├── config
    ├── entity
    ├── graph
    │   └── model
    ├── repository
    │   └── repository_mock
    └── usecase
        └── usecase_mock
```

- `cmd`
  - The directory for command line applications i.e. main packages.
- `internal`
  - The location for application implementations.
- `internal/config`
  - The package to represent the application configuration. You should not put the package-local config on this package. Put these configs on each packages, and embed them into `config.Config` struct.
- `internal/entity`
  - The package to place the "entity", so-called models. There are also "pure" functions and simple methods, but the complicated domain logic which has side-effects should not be placed on this package.
- `internal/graph`
  - The place for gqlgen resolvers. The implementations of GraphQL models are placed at `internal/graph/model`.
- `repository`
  - Put implementations which fetches the entities from the database.
- `usecase`
  - A domain logic depends on multiple models and repositories or has side effects should be placed here. A use case can be depends on repositories, entities, and other use cases. Keep the use cases as simple as possible because complicated domain logics are hard to test and maintain. We prefer pure functions and entity methods if there are no side effects. If there are multiple side effects, consider separating use cases. This "use case" design is inspired by [Android's domain layer desgin guide](https://developer.android.com/topic/architecture/domain-layer). Please refer to that document when necessary.
