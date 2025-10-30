# Quick Start Guide

## Test the Application Locally

### 1. Start the Server
```bash
cd /Users/narayan/Developer/starwars-search-server
go run ./cmd/starwars-search-server
```

You should see:
```
INFO: Starting Star Wars Search Server
INFO: Server port: 8080
INFO: Database path: ./starwars.db
INFO: Running database migrations...
Applied migration: 001_create_tables.up.sql
INFO: Migrations completed successfully
INFO: Server is running at http://localhost:8080
INFO: GraphQL Playground available at http://localhost:8080/
INFO: GraphQL endpoint at http://localhost:8080/graphql
```

### 2. Open GraphQL Playground
Open your browser and go to: http://localhost:8080/

### 3. Test the Required "Darth Maul" Case

In the GraphQL Playground, run this query:

```graphql
query DarthMaulTest {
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

**Expected Result:**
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
          "name": "FC-20 speeder bike",
          "model": "FC-20 speeder bike",
          "manufacturer": "Aratech Repulsor Company"
        }
      ],
      "searchedAt": "2025-10-30T..."
    }
  }
}
```

### 4. Save a Search Result

```graphql
mutation SaveDarthMaul {
  saveSearchResult(name: "Darth Maul") {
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

### 5. Retrieve Saved Results

```graphql
query GetAllSaved {
  getSavedResults {
    id
    characterName
    films {
      title
    }
    vehicles {
      name
    }
    searchedAt
  }
}
```

## Additional Test Cases

### Luke Skywalker (has multiple films and vehicles)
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

### Obi-Wan Kenobi
```graphql
query {
  searchCharacter(name: "Obi-Wan Kenobi") {
    characterName
    films {
      title
    }
  }
}
```

## Run Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test ./... -cover

# Run tests verbosely
go test ./... -v
```

## Build and Run with Docker

```bash
# Build and start with Docker Compose
docker-compose up --build

# In another terminal, test the API
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d '{"query":"{ searchCharacter(name: \"Darth Maul\") { characterName films { title } vehicles { name } } }"}'

# Stop the service
docker-compose down
```

## Database Inspection

The SQLite database is created at `./starwars.db`. You can inspect it using:

```bash
# Open the database
sqlite3 starwars.db

# View tables
.tables

# View saved search results
SELECT * FROM search_results;

# View films
SELECT sr.character_name, f.title 
FROM search_results sr 
JOIN films f ON sr.id = f.result_id;

# Exit
.quit
```

## Troubleshooting

### Clean Database and Start Fresh
```bash
rm starwars.db
go run ./cmd/starwars-search-server
```
