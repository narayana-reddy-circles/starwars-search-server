package graphql

import (
	"context"
)

// SaveSearchResult is the resolver for the saveSearchResult field.
func (r *mutationResolver) SaveSearchResult(ctx context.Context, name string) (*CharacterResult, error) {
	result, err := r.service.SaveSearchResult(ctx, name)
	if err != nil {
		return nil, err
	}
	return convertToGraphQLResult(result), nil
}

// SearchCharacter is the resolver for the searchCharacter field.
func (r *queryResolver) SearchCharacter(ctx context.Context, name string) (*CharacterResult, error) {
	result, err := r.service.SearchCharacter(ctx, name)
	if err != nil {
		return nil, err
	}
	return convertToGraphQLResult(result), nil
}

// GetSavedResults is the resolver for the getSavedResults field.
func (r *queryResolver) GetSavedResults(ctx context.Context) ([]*CharacterResult, error) {
	results, err := r.service.GetSavedResults(ctx)
	if err != nil {
		return nil, err
	}

	graphqlResults := make([]*CharacterResult, len(results))
	for i, result := range results {
		graphqlResults[i] = convertToGraphQLResult(result)
	}
	return graphqlResults, nil
}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
