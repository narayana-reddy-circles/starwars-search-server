package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/narayan/starwars-search-server/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) (*sql.DB, func()) {
	// Use a unique temp file for each test
	tmpFile := fmt.Sprintf("/tmp/test_%s.db", t.Name())
	db, err := sql.Open("sqlite", tmpFile)
	require.NoError(t, err)

	// Enable foreign keys
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	// Create schema - execute each statement separately
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS search_results (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			character_name TEXT NOT NULL,
			searched_at DATETIME NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`)
	require.NoError(t, err)

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS films (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			result_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			episode_id INTEGER NOT NULL,
			release_date TEXT NOT NULL,
			FOREIGN KEY (result_id) REFERENCES search_results(id) ON DELETE CASCADE
		)
	`)
	require.NoError(t, err)

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS vehicles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			result_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			model TEXT NOT NULL,
			manufacturer TEXT NOT NULL,
			FOREIGN KEY (result_id) REFERENCES search_results(id) ON DELETE CASCADE
		)
	`)
	require.NoError(t, err)

	cleanup := func() {
		db.Close()
		os.Remove(tmpFile)
	}

	return db, cleanup
}

func TestSQLiteRepository_SaveAndGetSearchResult(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// Create a test result
	result := &core.CharacterResult{
		CharacterName: "Darth Maul",
		Films: []core.Film{
			{
				Title:       "The Phantom Menace",
				EpisodeID:   1,
				ReleaseDate: "1999-05-19",
			},
		},
		Vehicles: []core.Vehicle{
			{
				Name:         "FC-20 speeder bike",
				Model:        "FC-20 speeder bike",
				Manufacturer: "Aratech Repulsor Company",
			},
		},
		SearchedAt: time.Now(),
	}

	// Save the result
	err := repo.SaveSearchResult(ctx, result)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)

	// Retrieve the result by name
	retrieved, err := repo.GetSearchResultByName(ctx, "Darth Maul")
	require.NoError(t, err)
	require.NotNil(t, retrieved)

	assert.Equal(t, "Darth Maul", retrieved.CharacterName)
	assert.Len(t, retrieved.Films, 1)
	assert.Equal(t, "The Phantom Menace", retrieved.Films[0].Title)
	assert.Len(t, retrieved.Vehicles, 1)
	assert.Equal(t, "FC-20 speeder bike", retrieved.Vehicles[0].Name)
}

func TestSQLiteRepository_GetAllSearchResults(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// Save multiple results
	results := []*core.CharacterResult{
		{
			CharacterName: "Luke Skywalker",
			Films:         []core.Film{{Title: "A New Hope", EpisodeID: 4, ReleaseDate: "1977-05-25"}},
			Vehicles:      []core.Vehicle{},
			SearchedAt:    time.Now(),
		},
		{
			CharacterName: "Darth Vader",
			Films:         []core.Film{{Title: "A New Hope", EpisodeID: 4, ReleaseDate: "1977-05-25"}},
			Vehicles:      []core.Vehicle{},
			SearchedAt:    time.Now(),
		},
	}

	for _, result := range results {
		err := repo.SaveSearchResult(ctx, result)
		require.NoError(t, err)
	}

	// Get all results
	allResults, err := repo.GetAllSearchResults(ctx)
	require.NoError(t, err)
	assert.Len(t, allResults, 2)
}

func TestSQLiteRepository_GetSearchResultByName_NotFound(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// Try to get a non-existent result
	result, err := repo.GetSearchResultByName(ctx, "NonExistent")
	require.NoError(t, err)
	assert.Nil(t, result)
}

func TestSQLiteRepository_SaveSearchResult_WithMultipleFilmsAndVehicles(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// Create a test result with multiple films and vehicles
	searchTime := time.Now().Truncate(time.Second)
	result := &core.CharacterResult{
		CharacterName: "Luke Skywalker",
		Films: []core.Film{
			{
				Title:       "A New Hope",
				EpisodeID:   4,
				ReleaseDate: "1977-05-25",
			},
			{
				Title:       "The Empire Strikes Back",
				EpisodeID:   5,
				ReleaseDate: "1980-05-17",
			},
			{
				Title:       "Return of the Jedi",
				EpisodeID:   6,
				ReleaseDate: "1983-05-25",
			},
		},
		Vehicles: []core.Vehicle{
			{
				Name:         "Snowspeeder",
				Model:        "t-47 airspeeder",
				Manufacturer: "Incom corporation",
			},
			{
				Name:         "Imperial Speeder Bike",
				Model:        "74-Z speeder bike",
				Manufacturer: "Aratech Repulsor Company",
			},
		},
		SearchedAt: searchTime,
	}

	// Save the result
	err := repo.SaveSearchResult(ctx, result)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)

	// Retrieve the result by name
	retrieved, err := repo.GetSearchResultByName(ctx, "Luke Skywalker")
	require.NoError(t, err)
	require.NotNil(t, retrieved)

	// Verify character name
	assert.Equal(t, "Luke Skywalker", retrieved.CharacterName)

	// Verify all films
	require.Len(t, retrieved.Films, 3)
	assert.Equal(t, "A New Hope", retrieved.Films[0].Title)
	assert.Equal(t, 4, retrieved.Films[0].EpisodeID)
	assert.Equal(t, "1977-05-25", retrieved.Films[0].ReleaseDate)
	assert.Equal(t, "The Empire Strikes Back", retrieved.Films[1].Title)
	assert.Equal(t, 5, retrieved.Films[1].EpisodeID)
	assert.Equal(t, "Return of the Jedi", retrieved.Films[2].Title)
	assert.Equal(t, 6, retrieved.Films[2].EpisodeID)

	// Verify all vehicles
	require.Len(t, retrieved.Vehicles, 2)
	assert.Equal(t, "Snowspeeder", retrieved.Vehicles[0].Name)
	assert.Equal(t, "t-47 airspeeder", retrieved.Vehicles[0].Model)
	assert.Equal(t, "Incom corporation", retrieved.Vehicles[0].Manufacturer)
	assert.Equal(t, "Imperial Speeder Bike", retrieved.Vehicles[1].Name)
	assert.Equal(t, "74-Z speeder bike", retrieved.Vehicles[1].Model)
	assert.Equal(t, "Aratech Repulsor Company", retrieved.Vehicles[1].Manufacturer)

	// Verify SearchedAt is preserved (within reasonable time difference due to DB roundtrip)
	assert.WithinDuration(t, searchTime, retrieved.SearchedAt, time.Second)
}

func TestSQLiteRepository_SaveSearchResult_WithNoFilmsOrVehicles(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// Create a test result with no films or vehicles
	result := &core.CharacterResult{
		CharacterName: "Unknown Character",
		Films:         []core.Film{},
		Vehicles:      []core.Vehicle{},
		SearchedAt:    time.Now(),
	}

	// Save the result
	err := repo.SaveSearchResult(ctx, result)
	require.NoError(t, err)
	assert.NotEmpty(t, result.ID)

	// Retrieve the result
	retrieved, err := repo.GetSearchResultByName(ctx, "Unknown Character")
	require.NoError(t, err)
	require.NotNil(t, retrieved)

	assert.Equal(t, "Unknown Character", retrieved.CharacterName)
	assert.Empty(t, retrieved.Films)
	assert.Empty(t, retrieved.Vehicles)
}

func TestSQLiteRepository_GetAllSearchResults_OrderedByDate(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// Create results with different timestamps
	baseTime := time.Now()
	results := []*core.CharacterResult{
		{
			CharacterName: "First",
			Films:         []core.Film{{Title: "Film A", EpisodeID: 1, ReleaseDate: "2020-01-01"}},
			Vehicles:      []core.Vehicle{},
			SearchedAt:    baseTime.Add(-2 * time.Hour),
		},
		{
			CharacterName: "Second",
			Films:         []core.Film{{Title: "Film B", EpisodeID: 2, ReleaseDate: "2020-01-02"}},
			Vehicles:      []core.Vehicle{},
			SearchedAt:    baseTime.Add(-1 * time.Hour),
		},
		{
			CharacterName: "Third",
			Films:         []core.Film{{Title: "Film C", EpisodeID: 3, ReleaseDate: "2020-01-03"}},
			Vehicles:      []core.Vehicle{},
			SearchedAt:    baseTime,
		},
	}

	// Save all results
	for _, result := range results {
		err := repo.SaveSearchResult(ctx, result)
		require.NoError(t, err)
	}

	// Get all results - should be ordered by SearchedAt DESC (newest first)
	allResults, err := repo.GetAllSearchResults(ctx)
	require.NoError(t, err)
	require.Len(t, allResults, 3)

	// Verify order (newest first)
	assert.Equal(t, "Third", allResults[0].CharacterName)
	assert.Equal(t, "Second", allResults[1].CharacterName)
	assert.Equal(t, "First", allResults[2].CharacterName)
}

func TestSQLiteRepository_GetSearchResultByName_ReturnsLatest(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// Save the same character twice with different timestamps
	baseTime := time.Now()
	oldResult := &core.CharacterResult{
		CharacterName: "Luke Skywalker",
		Films:         []core.Film{{Title: "Old Film", EpisodeID: 1, ReleaseDate: "2020-01-01"}},
		Vehicles:      []core.Vehicle{},
		SearchedAt:    baseTime.Add(-1 * time.Hour),
	}

	newResult := &core.CharacterResult{
		CharacterName: "Luke Skywalker",
		Films:         []core.Film{{Title: "New Film", EpisodeID: 2, ReleaseDate: "2020-01-02"}},
		Vehicles:      []core.Vehicle{{Name: "New Vehicle", Model: "Model X", Manufacturer: "Maker Y"}},
		SearchedAt:    baseTime,
	}

	err := repo.SaveSearchResult(ctx, oldResult)
	require.NoError(t, err)

	err = repo.SaveSearchResult(ctx, newResult)
	require.NoError(t, err)

	// Get by name should return the latest one
	retrieved, err := repo.GetSearchResultByName(ctx, "Luke Skywalker")
	require.NoError(t, err)
	require.NotNil(t, retrieved)

	// Should have the new film, not the old one
	require.Len(t, retrieved.Films, 1)
	assert.Equal(t, "New Film", retrieved.Films[0].Title)
	require.Len(t, retrieved.Vehicles, 1)
	assert.Equal(t, "New Vehicle", retrieved.Vehicles[0].Name)
}

func TestSQLiteRepository_GetAllSearchResults_EmptyDatabase(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// Get all results from empty database
	results, err := repo.GetAllSearchResults(ctx)
	require.NoError(t, err)
	assert.Empty(t, results)
}

func TestRunMigrations_SuccessfullyAppliesAllNewMigrations(t *testing.T) {
	// Create a temporary directory for migrations
	tmpDir := t.TempDir()
	
	// Create a test migration file
	migrationContent := `CREATE TABLE test_table (id INTEGER PRIMARY KEY, name TEXT);`
	migrationFile := fmt.Sprintf("%s/001_test_migration.up.sql", tmpDir)
	err := os.WriteFile(migrationFile, []byte(migrationContent), 0644)
	require.NoError(t, err)

	// Create a second migration file
	migration2Content := `CREATE TABLE test_table2 (id INTEGER PRIMARY KEY, value TEXT);`
	migration2File := fmt.Sprintf("%s/002_second_migration.up.sql", tmpDir)
	err = os.WriteFile(migration2File, []byte(migration2Content), 0644)
	require.NoError(t, err)

	// Open a temporary database
	dbPath := fmt.Sprintf("/tmp/test_migrations_%s.db", t.Name())
	defer os.Remove(dbPath)
	db, err := sql.Open("sqlite", dbPath)
	require.NoError(t, err)
	defer db.Close()

	// Run migrations
	err = RunMigrations(db, tmpDir)
	require.NoError(t, err)

	// Verify schema_migrations table exists and has correct entries
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 2, count, "Expected 2 migrations to be recorded")

	// Verify migration versions were recorded
	rows, err := db.Query("SELECT version FROM schema_migrations ORDER BY version")
	require.NoError(t, err)
	defer rows.Close()

	var versions []string
	for rows.Next() {
		var version string
		err := rows.Scan(&version)
		require.NoError(t, err)
		versions = append(versions, version)
	}
	assert.Equal(t, []string{"001_test_migration", "002_second_migration"}, versions)

	// Verify test tables were created
	var tableName string
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='test_table'").Scan(&tableName)
	require.NoError(t, err)
	assert.Equal(t, "test_table", tableName)

	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='test_table2'").Scan(&tableName)
	require.NoError(t, err)
	assert.Equal(t, "test_table2", tableName)

	// Run migrations again - should be idempotent
	err = RunMigrations(db, tmpDir)
	require.NoError(t, err)

	// Verify count is still 2
	err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 2, count, "Expected migrations to be idempotent")
}

func TestRunMigrations_SkipsAlreadyAppliedMigrations(t *testing.T) {
	tmpDir := t.TempDir()
	
	// Create initial migration
	migrationContent := `CREATE TABLE test_table (id INTEGER PRIMARY KEY);`
	err := os.WriteFile(fmt.Sprintf("%s/001_initial.up.sql", tmpDir), []byte(migrationContent), 0644)
	require.NoError(t, err)

	dbPath := fmt.Sprintf("/tmp/test_skip_migrations_%s.db", t.Name())
	defer os.Remove(dbPath)
	db, err := sql.Open("sqlite", dbPath)
	require.NoError(t, err)
	defer db.Close()

	// Run migrations first time
	err = RunMigrations(db, tmpDir)
	require.NoError(t, err)

	// Add a new migration
	migration2Content := `CREATE TABLE test_table2 (id INTEGER PRIMARY KEY);`
	err = os.WriteFile(fmt.Sprintf("%s/002_new.up.sql", tmpDir), []byte(migration2Content), 0644)
	require.NoError(t, err)

	// Run migrations again
	err = RunMigrations(db, tmpDir)
	require.NoError(t, err)

	// Verify both migrations are recorded
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 2, count)

	// Verify both tables exist
	var tableName string
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='test_table'").Scan(&tableName)
	require.NoError(t, err)
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='test_table2'").Scan(&tableName)
	require.NoError(t, err)
}

func TestSaveSearchResult_HandlesTransactionErrorsAndRollsBack(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// Drop the films table to cause an error during transaction
	_, err := db.Exec("DROP TABLE films")
	require.NoError(t, err)

	result := &core.CharacterResult{
		CharacterName: "Luke Skywalker",
		SearchedAt:    time.Now(),
		Films: []core.Film{
			{Title: "A New Hope", EpisodeID: 4, ReleaseDate: "1977-05-25"},
		},
		Vehicles: []core.Vehicle{},
	}

	// Attempt to save - should fail
	err = repo.SaveSearchResult(ctx, result)
	assert.Error(t, err, "Expected SaveSearchResult to fail when films table is missing")

	// Verify transaction was rolled back - search_results should be empty
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM search_results").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count, "Expected no search results after rollback")
}

func TestSaveSearchResult_RollsBackOnVehicleInsertError(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteRepository(db)
	ctx := context.Background()

	// Drop the vehicles table to cause an error during vehicle insertion
	_, err := db.Exec("DROP TABLE vehicles")
	require.NoError(t, err)

	result := &core.CharacterResult{
		CharacterName: "Luke Skywalker",
		SearchedAt:    time.Now(),
		Films:         []core.Film{},
		Vehicles: []core.Vehicle{
			{Name: "X-wing", Model: "T-65", Manufacturer: "Incom"},
		},
	}

	// Attempt to save - should fail
	err = repo.SaveSearchResult(ctx, result)
	assert.Error(t, err, "Expected SaveSearchResult to fail when vehicles table is missing")

	// Verify transaction was rolled back - search_results should be empty
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM search_results").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count, "Expected no search results after rollback")
}

func TestSaveSearchResult_RollsBackWhenContextCanceled(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSQLiteRepository(db)
	
	// Create a context that's already canceled
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	result := &core.CharacterResult{
		CharacterName: "Luke Skywalker",
		SearchedAt:    time.Now(),
		Films: []core.Film{
			{Title: "A New Hope", EpisodeID: 4, ReleaseDate: "1977-05-25"},
		},
		Vehicles: []core.Vehicle{},
	}

	// Attempt to save with canceled context
	err := repo.SaveSearchResult(ctx, result)
	assert.Error(t, err, "Expected SaveSearchResult to fail with canceled context")

	// Verify no data was saved
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM search_results").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count, "Expected no search results when context is canceled")
}
