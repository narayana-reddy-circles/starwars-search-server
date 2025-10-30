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

## GraphQL API Documentation

### Schema

The GraphQL schema defines the following types and operations:

#### Types

**CharacterResult**
```graphql
type CharacterResult {
  id: ID!
  characterName: String!
  films: [Film!]!
  vehicles: [Vehicle!]!
  searchedAt: String!
}
```

**Film**
```graphql
type Film {
  title: String!
  episodeId: Int!
  releaseDate: String!
}
```

**Vehicle**
```graphql
type Vehicle {
  name: String!
  model: String!
  manufacturer: String!
}
```

### API Endpoints

#### Query: searchCharacter

Searches for a Star Wars character by name and returns their films and vehicles.

**Input:**
- `name` (String!, required): The character name to search for

**Returns:** `CharacterResult!`

**Example:**
```graphql
query {
  searchCharacter(name: "Darth Maul") {
    characterName
    films {
      title
      episodeId
      releaseDate
    }
    vehicles {
      name
      model
      manufacturer
    }
    searchedAt
  }
}
```

**Response:**
```json
{
  "data": {
    "searchCharacter": {
      "characterName": "Darth Maul",
      "films": [
        {
          "title": "The Phantom Menace",
          "episodeId": 1,
          "releaseDate": "1999-05-19"
        }
      ],
      "vehicles": [
        {
          "name": "Sith speeder",
          "model": "FC-20 speeder bike",
          "manufacturer": "Razalon"
        }
      ],
      "searchedAt": "2025-10-30T13:11:52+05:30"
    }
  }
}
```

#### Query: getSavedResults

Retrieves all previously saved search results from the database.

**Input:** None

**Returns:** `[CharacterResult!]!`

**Example:**
```graphql
query {
  getSavedResults {
    id
    characterName
    films {
      title
    }
    vehicles {
      name
      model
    }
    searchedAt
  }
}
```

#### Mutation: saveSearchResult

Searches for a character and saves the result to the database.

**Input:**
- `name` (String!, required): The character name to search for and save

**Returns:** `CharacterResult!`

**Example:**
```graphql
mutation {
  saveSearchResult(name: "Luke Skywalker") {
    id
    characterName
    films {
      title
    }
    vehicles {
      name
    }
  }
}
```

## Data Model

### Database Schema

The application uses SQLite with the following schema:

#### search_results table
Stores the main search result information.

| Column | Type | Description |
|--------|------|-------------|
| id | INTEGER | Primary key, auto-increment |
| character_name | TEXT | Name of the Star Wars character |
| searched_at | DATETIME | Timestamp when the search was performed |
| created_at | DATETIME | Record creation timestamp |

**Indexes:**
- `idx_search_results_character_name` on `character_name`

#### films table
Stores film information associated with each search result.

| Column | Type | Description |
|--------|------|-------------|
| id | INTEGER | Primary key, auto-increment |
| result_id | INTEGER | Foreign key to search_results(id) |
| title | TEXT | Film title |
| episode_id | INTEGER | Episode number |
| release_date | TEXT | Release date (YYYY-MM-DD format) |

**Foreign Keys:**
- `result_id` references `search_results(id)` with CASCADE delete

**Indexes:**
- `idx_films_result_id` on `result_id`

#### vehicles table
Stores vehicle information associated with each search result.

| Column | Type | Description |
|--------|------|-------------|
| id | INTEGER | Primary key, auto-increment |
| result_id | INTEGER | Foreign key to search_results(id) |
| name | TEXT | Vehicle name |
| model | TEXT | Vehicle model |
| manufacturer | TEXT | Vehicle manufacturer |

**Foreign Keys:**
- `result_id` references `search_results(id)` with CASCADE delete

**Indexes:**
- `idx_vehicles_result_id` on `result_id`

### Entity Relationships

```
search_results (1) ──< (many) films
search_results (1) ──< (many) vehicles
```

Each search result can have multiple films and vehicles associated with it, creating a one-to-many relationship.

## Sample Test Cases

### Test Case 1: Darth Maul (Required Test)

**Query:**
```graphql
query {
  searchCharacter(name: "Darth Maul") {
    characterName
    films {
      title
      episodeId
    }
    vehicles {
      name
      model
    }
  }
}
```

**Expected Result:**
- Film(s): "The Phantom Menace"
- Vehicle(s): "FC-20 speeder bike" (Sith speeder)

### Test Case 2: Luke Skywalker (Multiple Films and Vehicles)

**Query:**
```graphql
query {
  searchCharacter(name: "Luke Skywalker") {
    characterName
    films {
      title
    }
    vehicles {
      name
    }
  }
}
```

**Expected Result:**
- Multiple films including "A New Hope", "The Empire Strikes Back", "Return of the Jedi", "Revenge of the Sith"
- Multiple vehicles including "Snowspeeder", "Imperial Speeder Bike"

### Test Case 3: Obi-Wan Kenobi

**Query:**
```graphql
query {
  searchCharacter(name: "Obi-Wan Kenobi") {
    characterName
    films {
      title
    }
    vehicles {
      name
    }
  }
}
```

### Test Case 4: Save and Retrieve Results

**Step 1 - Save:**
```graphql
mutation {
  saveSearchResult(name: "Darth Maul") {
    id
    characterName
  }
}
```

**Step 2 - Retrieve:**
```graphql
query {
  getSavedResults {
    id
    characterName
    films {
      title
    }
    searchedAt
  }
}
```

### Test Case 5: Character Not Found

**Query:**
```graphql
query {
  searchCharacter(name: "Invalid Character Name") {
    characterName
  }
}
```

**Expected Result:** Error message indicating character not found

## Assumptions and Design Decisions

### Assumptions

1. **SWAPI Availability**: The Star Wars API (swapi.dev) is assumed to be available and functioning. The system will return errors if the API is down.

2. **Character Name Matching**: SWAPI's search is case-insensitive and performs partial matching. The first matching result is returned.

3. **Data Freshness**: The system always fetches fresh data from SWAPI when searching. Saved results represent a snapshot at the time of saving.

4. **Duplicate Saves**: The system allows saving the same character multiple times, creating separate records with different timestamps.

### Design Decisions

1. **Pure Go SQLite Driver**: Chose `modernc.org/sqlite` over `mattn/go-sqlite3` to avoid CGO dependencies, making builds simpler and more portable.

2. **Schema-First GraphQL**: Used gqlgen's schema-first approach for type safety and better developer experience.

3. **Concurrent Data Fetching**: Films and vehicles are fetched in parallel using goroutines to minimize latency when dealing with characters that have many associated resources.

4. **Mutation Design**: The `saveSearchResult` mutation takes a character name (not a full result object) to ensure data consistency with SWAPI and prevent clients from saving arbitrary data.

5. **Database Normalization**: Films and vehicles are stored in separate tables with foreign keys rather than JSON blobs for better queryability and data integrity.

6. **Migration System**: Implemented a simple file-based migration system for easy schema versioning and deployment.

7. **Context Propagation**: All operations use context for timeout handling and graceful cancellation.

8. **Error Handling**: Errors are wrapped with context information using `fmt.Errorf` with `%w` for proper error chain handling.

9. **HTTP Timeout**: SWAPI client has a 10-second timeout to prevent indefinite hanging on slow network conditions.

10. **Indexes**: Added indexes on frequently queried fields (character_name, result_id) for optimal query performance.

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
