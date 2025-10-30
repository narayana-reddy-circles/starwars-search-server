package core

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCharacterResult_AllFields(t *testing.T) {
	// Test that CharacterResult correctly models all fields
	searchTime := time.Now()

	result := &CharacterResult{
		ID:            "123",
		CharacterName: "Luke Skywalker",
		Films: []Film{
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
		},
		Vehicles: []Vehicle{
			{
				Name:         "Snowspeeder",
				Model:        "t-47 airspeeder",
				Manufacturer: "Incom corporation",
			},
		},
		SearchedAt: searchTime,
	}

	// Verify all fields are accessible and correctly set
	assert.Equal(t, "123", result.ID)
	assert.Equal(t, "Luke Skywalker", result.CharacterName)
	assert.Len(t, result.Films, 2)
	assert.Len(t, result.Vehicles, 1)
	assert.Equal(t, searchTime, result.SearchedAt)
}

func TestCharacterResult_EmptyFilmsAndVehicles(t *testing.T) {
	// Test CharacterResult with empty films and vehicles
	result := &CharacterResult{
		ID:            "456",
		CharacterName: "Unknown Character",
		Films:         []Film{},
		Vehicles:      []Vehicle{},
		SearchedAt:    time.Now(),
	}

	assert.Equal(t, "456", result.ID)
	assert.Equal(t, "Unknown Character", result.CharacterName)
	assert.Empty(t, result.Films)
	assert.Empty(t, result.Vehicles)
	assert.False(t, result.SearchedAt.IsZero())
}

func TestCharacterResult_NilFilmsAndVehicles(t *testing.T) {
	// Test CharacterResult with nil films and vehicles (valid in Go)
	result := &CharacterResult{
		ID:            "789",
		CharacterName: "Test Character",
		Films:         nil,
		Vehicles:      nil,
		SearchedAt:    time.Now(),
	}

	assert.Equal(t, "789", result.ID)
	assert.Equal(t, "Test Character", result.CharacterName)
	assert.Nil(t, result.Films)
	assert.Nil(t, result.Vehicles)
	assert.False(t, result.SearchedAt.IsZero())
}

func TestFilm_AllFields(t *testing.T) {
	// Test that Film struct correctly models all fields
	film := Film{
		Title:       "The Phantom Menace",
		EpisodeID:   1,
		ReleaseDate: "1999-05-19",
	}

	assert.Equal(t, "The Phantom Menace", film.Title)
	assert.Equal(t, 1, film.EpisodeID)
	assert.Equal(t, "1999-05-19", film.ReleaseDate)
}

func TestFilm_ZeroValues(t *testing.T) {
	// Test Film with zero values
	film := Film{}

	assert.Empty(t, film.Title)
	assert.Equal(t, 0, film.EpisodeID)
	assert.Empty(t, film.ReleaseDate)
}

func TestVehicle_AllFields(t *testing.T) {
	// Test that Vehicle struct correctly models all fields
	vehicle := Vehicle{
		Name:         "X-wing",
		Model:        "T-65 X-wing",
		Manufacturer: "Incom Corporation",
	}

	assert.Equal(t, "X-wing", vehicle.Name)
	assert.Equal(t, "T-65 X-wing", vehicle.Model)
	assert.Equal(t, "Incom Corporation", vehicle.Manufacturer)
}

func TestVehicle_ZeroValues(t *testing.T) {
	// Test Vehicle with zero values
	vehicle := Vehicle{}

	assert.Empty(t, vehicle.Name)
	assert.Empty(t, vehicle.Model)
	assert.Empty(t, vehicle.Manufacturer)
}

func TestCharacterResult_ComplexScenario(t *testing.T) {
	// Test CharacterResult with complex data similar to real API responses
	searchTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	result := &CharacterResult{
		ID:            "1",
		CharacterName: "Darth Vader",
		Films: []Film{
			{Title: "A New Hope", EpisodeID: 4, ReleaseDate: "1977-05-25"},
			{Title: "The Empire Strikes Back", EpisodeID: 5, ReleaseDate: "1980-05-17"},
			{Title: "Return of the Jedi", EpisodeID: 6, ReleaseDate: "1983-05-25"},
			{Title: "Revenge of the Sith", EpisodeID: 3, ReleaseDate: "2005-05-19"},
		},
		Vehicles: []Vehicle{
			{Name: "TIE Advanced x1", Model: "Twin Ion Engine Advanced x1", Manufacturer: "Sienar Fleet Systems"},
		},
		SearchedAt: searchTime,
	}

	// Verify character data
	assert.Equal(t, "1", result.ID)
	assert.Equal(t, "Darth Vader", result.CharacterName)

	// Verify films count and content
	assert.Len(t, result.Films, 4)
	assert.Equal(t, "A New Hope", result.Films[0].Title)
	assert.Equal(t, 4, result.Films[0].EpisodeID)
	assert.Equal(t, "Revenge of the Sith", result.Films[3].Title)
	assert.Equal(t, 3, result.Films[3].EpisodeID)

	// Verify vehicles
	assert.Len(t, result.Vehicles, 1)
	assert.Equal(t, "TIE Advanced x1", result.Vehicles[0].Name)
	assert.Equal(t, "Twin Ion Engine Advanced x1", result.Vehicles[0].Model)
	assert.Equal(t, "Sienar Fleet Systems", result.Vehicles[0].Manufacturer)

	// Verify timestamp
	assert.Equal(t, 2024, result.SearchedAt.Year())
	assert.Equal(t, time.January, result.SearchedAt.Month())
	assert.Equal(t, 15, result.SearchedAt.Day())
}

func TestCharacterResult_Mutability(t *testing.T) {
	// Test that CharacterResult fields can be modified after creation
	result := &CharacterResult{
		ID:            "1",
		CharacterName: "Original Name",
		Films:         []Film{},
		Vehicles:      []Vehicle{},
		SearchedAt:    time.Now(),
	}

	// Modify fields
	result.CharacterName = "Modified Name"
	result.Films = append(result.Films, Film{Title: "New Film", EpisodeID: 1, ReleaseDate: "2020-01-01"})
	result.Vehicles = append(result.Vehicles, Vehicle{Name: "New Vehicle", Model: "Model X", Manufacturer: "Maker Y"})

	assert.Equal(t, "1", result.ID)
	assert.Equal(t, "Modified Name", result.CharacterName)
	assert.Len(t, result.Films, 1)
	assert.Len(t, result.Vehicles, 1)
	assert.Equal(t, "New Film", result.Films[0].Title)
	assert.Equal(t, "New Vehicle", result.Vehicles[0].Name)
	assert.False(t, result.SearchedAt.IsZero())
}
