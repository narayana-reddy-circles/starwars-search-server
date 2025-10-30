package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/narayan/starwars-search-server/internal/core"
)

// SQLiteRepository implements the Repository interface using SQLite
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository creates a new SQLite repository
func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

// SaveSearchResult saves a character search result to the database
func (r *SQLiteRepository) SaveSearchResult(ctx context.Context, result *core.CharacterResult) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Insert search result
	res, err := tx.ExecContext(ctx,
		`INSERT INTO search_results (character_name, searched_at) VALUES (?, ?)`,
		result.CharacterName, result.SearchedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert search result: %w", err)
	}

	resultID, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	// Insert films
	for _, film := range result.Films {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO films (result_id, title, episode_id, release_date) VALUES (?, ?, ?, ?)`,
			resultID, film.Title, film.EpisodeID, film.ReleaseDate,
		)
		if err != nil {
			return fmt.Errorf("failed to insert film: %w", err)
		}
	}

	// Insert vehicles
	for _, vehicle := range result.Vehicles {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO vehicles (result_id, name, model, manufacturer) VALUES (?, ?, ?, ?)`,
			resultID, vehicle.Name, vehicle.Model, vehicle.Manufacturer,
		)
		if err != nil {
			return fmt.Errorf("failed to insert vehicle: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Update the result ID
	result.ID = fmt.Sprintf("%d", resultID)

	return nil
}

// GetAllSearchResults retrieves all saved search results
func (r *SQLiteRepository) GetAllSearchResults(ctx context.Context) ([]*core.CharacterResult, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, character_name, searched_at FROM search_results ORDER BY searched_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query search results: %w", err)
	}
	defer rows.Close()

	var results []*core.CharacterResult
	for rows.Next() {
		var result core.CharacterResult
		var searchedAt time.Time
		if err := rows.Scan(&result.ID, &result.CharacterName, &searchedAt); err != nil {
			return nil, fmt.Errorf("failed to scan search result: %w", err)
		}
		result.SearchedAt = searchedAt

		// Load films
		films, err := r.getFilmsByResultID(ctx, result.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get films: %w", err)
		}
		result.Films = films

		// Load vehicles
		vehicles, err := r.getVehiclesByResultID(ctx, result.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get vehicles: %w", err)
		}
		result.Vehicles = vehicles

		results = append(results, &result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating search results: %w", err)
	}

	return results, nil
}

// GetSearchResultByName retrieves a search result by character name
func (r *SQLiteRepository) GetSearchResultByName(ctx context.Context, name string) (*core.CharacterResult, error) {
	var result core.CharacterResult
	var searchedAt time.Time

	err := r.db.QueryRowContext(ctx,
		`SELECT id, character_name, searched_at FROM search_results WHERE character_name = ? ORDER BY searched_at DESC LIMIT 1`,
		name,
	).Scan(&result.ID, &result.CharacterName, &searchedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query search result: %w", err)
	}

	result.SearchedAt = searchedAt

	// Load films
	films, err := r.getFilmsByResultID(ctx, result.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get films: %w", err)
	}
	result.Films = films

	// Load vehicles
	vehicles, err := r.getVehiclesByResultID(ctx, result.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get vehicles: %w", err)
	}
	result.Vehicles = vehicles

	return &result, nil
}

// getFilmsByResultID is a helper function to retrieve films for a given result
func (r *SQLiteRepository) getFilmsByResultID(ctx context.Context, resultID string) ([]core.Film, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT title, episode_id, release_date FROM films WHERE result_id = ?`,
		resultID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var films []core.Film
	for rows.Next() {
		var film core.Film
		if err := rows.Scan(&film.Title, &film.EpisodeID, &film.ReleaseDate); err != nil {
			return nil, err
		}
		films = append(films, film)
	}

	return films, rows.Err()
}

// getVehiclesByResultID is a helper function to retrieve vehicles for a given result
func (r *SQLiteRepository) getVehiclesByResultID(ctx context.Context, resultID string) ([]core.Vehicle, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT name, model, manufacturer FROM vehicles WHERE result_id = ?`,
		resultID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vehicles []core.Vehicle
	for rows.Next() {
		var vehicle core.Vehicle
		if err := rows.Scan(&vehicle.Name, &vehicle.Model, &vehicle.Manufacturer); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, vehicle)
	}

	return vehicles, rows.Err()
}
