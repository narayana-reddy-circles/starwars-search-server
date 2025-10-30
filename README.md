# Star Wars Character Search Server

A GraphQL API service built with Go that allows users to search for Star Wars characters via the Star Wars API (SWAPI), retrieve their associated films and vehicles, and store results in a local SQLite database.

## Features

- **GraphQL API** with schema-first design using gqlgen
- **SWAPI Integration** for fetching character, film, and vehicle data
- **SQLite Database** for persistent storage (pure Go, no CGO)
- **Concurrent Processing** for efficient data fetching
- **Comprehensive Testing** with unit and integration tests
- **Docker Support** for easy deployment

## Tech Stack

- **Language**: Go 1.22+
- **GraphQL**: gqlgen (type-safe, code-generation based)
- **Database**: SQLite with modernc.org/sqlite (pure Go driver)
- **External API**: SWAPI (swapi.dev)
- **Testing**: testify

## Project Structure

```
starwars-search-server/
├── cmd/
│   └── starwars-search-server/  # Application entrypoint
│       └── main.go
├── internal/
│   ├── api/graphql/             # GraphQL schema, resolvers, generated code
│   │   ├── schema.graphqls
│   │   ├── resolver.go
│   │   ├── converters.go
│   │   └── ...
│   ├── swapi/                   # SWAPI HTTP client
│   │   ├── client.go
│   │   └── types.go
│   ├── store/                   # Database layer (SQLite repository)
│   │   ├── repository.go
│   │   └── migrations.go
│   ├── core/                    # Domain types and business logic
│   │   ├── service.go
│   │   ├── types.go
│   │   └── interfaces.go
│   └── config/                  # Configuration management
│       └── config.go
├── migrations/                  # SQL migration files
│   ├── 001_create_tables.up.sql
│   └── 001_create_tables.down.sql
├── pkg/logger/                  # Logging utilities
│   └── logger.go
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## Quick Start

### Option 1: Run Locally

#### Prerequisites
- Go 1.22 or higher
- Git

#### Steps

1. **Clone the repository**
```bash
git clone <repository-url>
cd starwars-search-server
```

2. **Install dependencies**
```bash
go mod download
```

3. **Run the server**
```bash
go run ./cmd/starwars-search-server
```

The server will start on `http://localhost:8080`:
- **GraphQL Playground**: http://localhost:8080/
- **GraphQL Endpoint**: http://localhost:8080/graphql

### Option 2: Run with Docker

#### Prerequisites
- Docker
- Docker Compose

#### Steps

1. **Build and run with Docker Compose**
```bash
docker-compose up --build
```

2. **Access the API**
- **GraphQL Playground**: http://localhost:8080/
- **GraphQL Endpoint**: http://localhost:8080/graphql

3. **Stop the service**
```bash
docker-compose down
```

## Configuration

The application can be configured using environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | Port on which the server listens |
| `DB_PATH` | `./starwars.db` | Path to the SQLite database file |

Example:
```bash
export SERVER_PORT=3000
export DB_PATH=/data/mydb.db
go run ./cmd/starwars-search-server
```

## Testing

### Run All Tests
```bash
go test ./...
```

### Run Tests with Coverage
```bash
go test ./... -cover
```

### Run Tests Verbosely
```bash
go test ./... -v
```

### Run Specific Package Tests
```bash
go test ./internal/swapi -v
go test ./internal/store -v
go test ./internal/core -v
```

## Architecture & Design Decisions

### 1. Schema-First GraphQL with gqlgen
- **Why**: Type-safe resolver generation, automatic schema validation
- **Benefit**: Reduces boilerplate, catches errors at compile time

### 2. Repository Pattern
- **Why**: Abstracts database operations for better testability and maintainability
- **Benefit**: Easy to mock in tests, can swap database implementations

### 3. Pure Go SQLite Driver (modernc.org/sqlite)
- **Why**: No CGO dependencies, easier cross-compilation
- **Benefit**: Simpler builds, better portability

### 4. Concurrent Data Fetching
- **Why**: Films and vehicles are fetched in parallel using goroutines
- **Benefit**: Significant performance improvement for characters with many films/vehicles

### 5. Layered Architecture
- **API Layer**: GraphQL resolvers, request handling
- **Service Layer**: Business logic, orchestration
- **Repository Layer**: Data persistence
- **Client Layer**: External API integration

### 6. File-Based Migrations
- **Why**: Simple, version-controlled schema changes
- **Benefit**: Easy to track and rollback schema changes

## Development

### Build the Application
```bash
go build -o bin/starwars-search-server ./cmd/starwars-search-server
```

### Run the Application
```bash
./bin/starwars-search-server
```

### Regenerate GraphQL Code
If you modify the GraphQL schema, regenerate the code:
```bash
go run github.com/99designs/gqlgen generate
```

### Code Formatting
```bash
go fmt ./...
```

### Linting
```bash
go vet ./...
```
