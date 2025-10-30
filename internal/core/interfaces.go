package core

import "context"

// SWAPIClient defines the interface for the SWAPI client
type SWAPIClient interface {
	SearchCharacter(ctx context.Context, name string) (*CharacterResult, error)
}

// Repository defines the interface for data persistence
type Repository interface {
	SaveSearchResult(ctx context.Context, result *CharacterResult) error
	GetAllSearchResults(ctx context.Context) ([]*CharacterResult, error)
	GetSearchResultByName(ctx context.Context, name string) (*CharacterResult, error)
}

