package graphql

import (
	"github.com/narayan/starwars-search-server/internal/core"
)

// convertToGraphQLResult converts a core.CharacterResult to a GraphQL CharacterResult
func convertToGraphQLResult(coreResult *core.CharacterResult) *CharacterResult {
	films := make([]*Film, len(coreResult.Films))
	for i, coreFilm := range coreResult.Films {
		films[i] = &Film{
			Title:       coreFilm.Title,
			EpisodeID:   coreFilm.EpisodeID,
			ReleaseDate: coreFilm.ReleaseDate,
		}
	}

	vehicles := make([]*Vehicle, len(coreResult.Vehicles))
	for i, coreVehicle := range coreResult.Vehicles {
		vehicles[i] = &Vehicle{
			Name:         coreVehicle.Name,
			Model:        coreVehicle.Model,
			Manufacturer: coreVehicle.Manufacturer,
		}
	}

	return &CharacterResult{
		ID:            coreResult.ID,
		CharacterName: coreResult.CharacterName,
		Films:         films,
		Vehicles:      vehicles,
		SearchedAt:    coreResult.SearchedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

