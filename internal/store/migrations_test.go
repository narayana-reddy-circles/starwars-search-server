package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupEmptyTestDB creates a fresh database without any schema
func setupEmptyTestDB(t *testing.T) (*sql.DB, func()) {
	tmpFile := fmt.Sprintf("/tmp/test_migration_%s.db", t.Name())
	db, err := sql.Open("sqlite", tmpFile)
	require.NoError(t, err)

	// Enable foreign keys
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	cleanup := func() {
		db.Close()
		os.Remove(tmpFile)
	}

	return db, cleanup
}

// runMigration executes a migration SQL file
func runMigration(t *testing.T, db *sql.DB, migrationFile string) {
	projectRoot, err := filepath.Abs("../..")
	require.NoError(t, err)

	migrationPath := filepath.Join(projectRoot, "migrations", migrationFile)
	content, err := os.ReadFile(migrationPath)
	require.NoError(t, err, "Failed to read migration file: %s", migrationPath)

	_, err = db.Exec(string(content))
	require.NoError(t, err, "Failed to execute migration: %s", migrationFile)
}

// TestMigration001Up_TablesCreated verifies that the up migration creates all required tables
func TestMigration001Up_TablesCreated(t *testing.T) {
	db, cleanup := setupEmptyTestDB(t)
	defer cleanup()

	// Run the up migration
	runMigration(t, db, "001_create_tables.up.sql")

	// Verify search_results table exists with correct schema
	var tableName string
	err := db.QueryRow(`
		SELECT name FROM sqlite_master 
		WHERE type='table' AND name='search_results'
	`).Scan(&tableName)
	require.NoError(t, err)
	assert.Equal(t, "search_results", tableName)

	// Verify search_results columns
	rows, err := db.Query("PRAGMA table_info(search_results)")
	require.NoError(t, err)
	defer rows.Close()

	expectedColumns := map[string]struct {
		dataType   string
		notNull    bool
		primaryKey bool
	}{
		"id":             {"INTEGER", false, true},
		"character_name": {"TEXT", true, false},
		"searched_at":    {"DATETIME", true, false},
		"created_at":     {"DATETIME", true, false},
	}

	foundColumns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, primaryKey int
		var dfltValue sql.NullString

		err := rows.Scan(&cid, &name, &dataType, &notNull, &dfltValue, &primaryKey)
		require.NoError(t, err)

		foundColumns[name] = true
		if expected, exists := expectedColumns[name]; exists {
			assert.Equal(t, expected.dataType, dataType, "Column %s has wrong type", name)
			assert.Equal(t, expected.notNull, notNull == 1, "Column %s NOT NULL constraint mismatch", name)
			assert.Equal(t, expected.primaryKey, primaryKey == 1, "Column %s PRIMARY KEY constraint mismatch", name)
		}
	}

	// Verify all expected columns exist
	for colName := range expectedColumns {
		assert.True(t, foundColumns[colName], "Column %s not found in search_results table", colName)
	}

	// Verify films table exists
	err = db.QueryRow(`
		SELECT name FROM sqlite_master 
		WHERE type='table' AND name='films'
	`).Scan(&tableName)
	require.NoError(t, err)
	assert.Equal(t, "films", tableName)

	// Verify films columns
	rows, err = db.Query("PRAGMA table_info(films)")
	require.NoError(t, err)
	defer rows.Close()

	expectedFilmColumns := map[string]struct {
		dataType   string
		notNull    bool
		primaryKey bool
	}{
		"id":           {"INTEGER", false, true},
		"result_id":    {"INTEGER", true, false},
		"title":        {"TEXT", true, false},
		"episode_id":   {"INTEGER", true, false},
		"release_date": {"TEXT", true, false},
	}

	foundFilmColumns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, primaryKey int
		var dfltValue sql.NullString

		err := rows.Scan(&cid, &name, &dataType, &notNull, &dfltValue, &primaryKey)
		require.NoError(t, err)

		foundFilmColumns[name] = true
		if expected, exists := expectedFilmColumns[name]; exists {
			assert.Equal(t, expected.dataType, dataType, "Column %s has wrong type", name)
			assert.Equal(t, expected.notNull, notNull == 1, "Column %s NOT NULL constraint mismatch", name)
			assert.Equal(t, expected.primaryKey, primaryKey == 1, "Column %s PRIMARY KEY constraint mismatch", name)
		}
	}

	for colName := range expectedFilmColumns {
		assert.True(t, foundFilmColumns[colName], "Column %s not found in films table", colName)
	}

	// Verify vehicles table exists
	err = db.QueryRow(`
		SELECT name FROM sqlite_master 
		WHERE type='table' AND name='vehicles'
	`).Scan(&tableName)
	require.NoError(t, err)
	assert.Equal(t, "vehicles", tableName)

	// Verify vehicles columns
	rows, err = db.Query("PRAGMA table_info(vehicles)")
	require.NoError(t, err)
	defer rows.Close()

	expectedVehicleColumns := map[string]struct {
		dataType   string
		notNull    bool
		primaryKey bool
	}{
		"id":           {"INTEGER", false, true},
		"result_id":    {"INTEGER", true, false},
		"name":         {"TEXT", true, false},
		"model":        {"TEXT", true, false},
		"manufacturer": {"TEXT", true, false},
	}

	foundVehicleColumns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, primaryKey int
		var dfltValue sql.NullString

		err := rows.Scan(&cid, &name, &dataType, &notNull, &dfltValue, &primaryKey)
		require.NoError(t, err)

		foundVehicleColumns[name] = true
		if expected, exists := expectedVehicleColumns[name]; exists {
			assert.Equal(t, expected.dataType, dataType, "Column %s has wrong type", name)
			assert.Equal(t, expected.notNull, notNull == 1, "Column %s NOT NULL constraint mismatch", name)
			assert.Equal(t, expected.primaryKey, primaryKey == 1, "Column %s PRIMARY KEY constraint mismatch", name)
		}
	}

	for colName := range expectedVehicleColumns {
		assert.True(t, foundVehicleColumns[colName], "Column %s not found in vehicles table", colName)
	}
}

// TestMigration001Up_ForeignKeyConstraints verifies foreign key relationships
func TestMigration001Up_ForeignKeyConstraints(t *testing.T) {
	db, cleanup := setupEmptyTestDB(t)
	defer cleanup()

	// Run the up migration
	runMigration(t, db, "001_create_tables.up.sql")

	// Verify films table foreign key constraint
	rows, err := db.Query("PRAGMA foreign_key_list(films)")
	require.NoError(t, err)
	defer rows.Close()

	var foundFilmFK bool
	for rows.Next() {
		var id, seq int
		var table, from, to, onUpdate, onDelete, match string

		err := rows.Scan(&id, &seq, &table, &from, &to, &onUpdate, &onDelete, &match)
		require.NoError(t, err)

		if table == "search_results" && from == "result_id" && to == "id" {
			foundFilmFK = true
			assert.Equal(t, "CASCADE", onDelete, "Films foreign key should have ON DELETE CASCADE")
		}
	}
	assert.True(t, foundFilmFK, "Foreign key constraint not found on films.result_id")

	// Verify vehicles table foreign key constraint
	rows, err = db.Query("PRAGMA foreign_key_list(vehicles)")
	require.NoError(t, err)
	defer rows.Close()

	var foundVehicleFK bool
	for rows.Next() {
		var id, seq int
		var table, from, to, onUpdate, onDelete, match string

		err := rows.Scan(&id, &seq, &table, &from, &to, &onUpdate, &onDelete, &match)
		require.NoError(t, err)

		if table == "search_results" && from == "result_id" && to == "id" {
			foundVehicleFK = true
			assert.Equal(t, "CASCADE", onDelete, "Vehicles foreign key should have ON DELETE CASCADE")
		}
	}
	assert.True(t, foundVehicleFK, "Foreign key constraint not found on vehicles.result_id")

	// Test CASCADE DELETE behavior
	// Insert a search result
	result, err := db.Exec(`
		INSERT INTO search_results (character_name, searched_at) 
		VALUES ('Luke Skywalker', datetime('now'))
	`)
	require.NoError(t, err)
	resultID, err := result.LastInsertId()
	require.NoError(t, err)

	// Insert related films and vehicles
	_, err = db.Exec(`
		INSERT INTO films (result_id, title, episode_id, release_date) 
		VALUES (?, 'A New Hope', 4, '1977-05-25')
	`, resultID)
	require.NoError(t, err)

	_, err = db.Exec(`
		INSERT INTO vehicles (result_id, name, model, manufacturer) 
		VALUES (?, 'X-wing', 'T-65 X-wing', 'Incom Corporation')
	`, resultID)
	require.NoError(t, err)

	// Verify data was inserted
	var filmCount, vehicleCount int
	err = db.QueryRow("SELECT COUNT(*) FROM films WHERE result_id = ?", resultID).Scan(&filmCount)
	require.NoError(t, err)
	assert.Equal(t, 1, filmCount, "Film should be inserted")

	err = db.QueryRow("SELECT COUNT(*) FROM vehicles WHERE result_id = ?", resultID).Scan(&vehicleCount)
	require.NoError(t, err)
	assert.Equal(t, 1, vehicleCount, "Vehicle should be inserted")

	// Delete the parent search_result
	_, err = db.Exec("DELETE FROM search_results WHERE id = ?", resultID)
	require.NoError(t, err)

	// Verify cascaded deletion
	err = db.QueryRow("SELECT COUNT(*) FROM films WHERE result_id = ?", resultID).Scan(&filmCount)
	require.NoError(t, err)
	assert.Equal(t, 0, filmCount, "Films should be cascaded deleted")

	err = db.QueryRow("SELECT COUNT(*) FROM vehicles WHERE result_id = ?", resultID).Scan(&vehicleCount)
	require.NoError(t, err)
	assert.Equal(t, 0, vehicleCount, "Vehicles should be cascaded deleted")
}

// TestMigration001Up_IndexesCreated verifies that all indexes are created
func TestMigration001Up_IndexesCreated(t *testing.T) {
	db, cleanup := setupEmptyTestDB(t)
	defer cleanup()

	// Run the up migration
	runMigration(t, db, "001_create_tables.up.sql")

	// Query all indexes
	rows, err := db.Query(`
		SELECT name, tbl_name FROM sqlite_master 
		WHERE type='index' AND name LIKE 'idx_%'
		ORDER BY name
	`)
	require.NoError(t, err)
	defer rows.Close()

	expectedIndexes := map[string]string{
		"idx_search_results_character_name": "search_results",
		"idx_films_result_id":               "films",
		"idx_vehicles_result_id":            "vehicles",
	}

	foundIndexes := make(map[string]string)
	for rows.Next() {
		var name, tableName string
		err := rows.Scan(&name, &tableName)
		require.NoError(t, err)
		foundIndexes[name] = tableName
	}

	// Verify all expected indexes exist
	for indexName, expectedTable := range expectedIndexes {
		actualTable, exists := foundIndexes[indexName]
		assert.True(t, exists, "Index %s not found", indexName)
		if exists {
			assert.Equal(t, expectedTable, actualTable, "Index %s on wrong table", indexName)
		}
	}

	// Verify the indexed columns for each index
	// Check idx_search_results_character_name
	rows, err = db.Query("PRAGMA index_info(idx_search_results_character_name)")
	require.NoError(t, err)
	defer rows.Close()

	var foundCharacterNameIndex bool
	for rows.Next() {
		var seqno, cid int
		var name string
		err := rows.Scan(&seqno, &cid, &name)
		require.NoError(t, err)
		if name == "character_name" {
			foundCharacterNameIndex = true
		}
	}
	assert.True(t, foundCharacterNameIndex, "idx_search_results_character_name should index character_name column")

	// Check idx_films_result_id
	rows, err = db.Query("PRAGMA index_info(idx_films_result_id)")
	require.NoError(t, err)
	defer rows.Close()

	var foundFilmsResultIDIndex bool
	for rows.Next() {
		var seqno, cid int
		var name string
		err := rows.Scan(&seqno, &cid, &name)
		require.NoError(t, err)
		if name == "result_id" {
			foundFilmsResultIDIndex = true
		}
	}
	assert.True(t, foundFilmsResultIDIndex, "idx_films_result_id should index result_id column")

	// Check idx_vehicles_result_id
	rows, err = db.Query("PRAGMA index_info(idx_vehicles_result_id)")
	require.NoError(t, err)
	defer rows.Close()

	var foundVehiclesResultIDIndex bool
	for rows.Next() {
		var seqno, cid int
		var name string
		err := rows.Scan(&seqno, &cid, &name)
		require.NoError(t, err)
		if name == "result_id" {
			foundVehiclesResultIDIndex = true
		}
	}
	assert.True(t, foundVehiclesResultIDIndex, "idx_vehicles_result_id should index result_id column")
}

// TestMigration001Down_TablesDrop verifies that the down migration drops all tables
func TestMigration001Down_TablesDrop(t *testing.T) {
	db, cleanup := setupEmptyTestDB(t)
	defer cleanup()

	// Run the up migration first
	runMigration(t, db, "001_create_tables.up.sql")

	// Verify tables exist before running down migration
	var tableCount int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master 
		WHERE type='table' AND name IN ('search_results', 'films', 'vehicles')
	`).Scan(&tableCount)
	require.NoError(t, err)
	assert.Equal(t, 3, tableCount, "All three tables should exist before down migration")

	// Run the down migration
	runMigration(t, db, "001_create_tables.down.sql")

	// Verify tables no longer exist
	err = db.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master 
		WHERE type='table' AND name IN ('search_results', 'films', 'vehicles')
	`).Scan(&tableCount)
	require.NoError(t, err)
	assert.Equal(t, 0, tableCount, "All tables should be dropped after down migration")

	// Verify indexes are also dropped
	var indexCount int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master 
		WHERE type='index' AND name LIKE 'idx_%'
	`).Scan(&indexCount)
	require.NoError(t, err)
	assert.Equal(t, 0, indexCount, "All indexes should be dropped after down migration")
}
