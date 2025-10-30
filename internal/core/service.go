package core

import (
	"context"
)

// Service orchestrates character search operations
type Service struct {
	swapiClient SWAPIClient
	repository  Repository
}

// NewService creates a new service instance
func NewService(swapiClient SWAPIClient, repository Repository) *Service {
	return &Service{
		swapiClient: swapiClient,
		repository:  repository,
	}
}

// SearchCharacter searches for a character and returns their films and vehicles
func (s *Service) SearchCharacter(ctx context.Context, name string) (*CharacterResult, error) {
	result, err := s.swapiClient.SearchCharacter(ctx, name)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetSavedResults retrieves all saved search results
func (s *Service) GetSavedResults(ctx context.Context) ([]*CharacterResult, error) {
	results, err := s.repository.GetAllSearchResults(ctx)
	if err != nil {
		return nil, err
	}
	return results, nil
}

// SaveSearchResult searches for a character and saves the result
func (s *Service) SaveSearchResult(ctx context.Context, name string) (*CharacterResult, error) {
	// First, search for the character
	result, err := s.swapiClient.SearchCharacter(ctx, name)
	if err != nil {
		return nil, err
	}

	// Save to database
	if err := s.repository.SaveSearchResult(ctx, result); err != nil {
		return nil, err
	}

	return result, nil
}

