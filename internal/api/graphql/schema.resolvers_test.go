package graphql

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/narayan/starwars-search-server/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockSWAPIClient is a mock implementation of core.SWAPIClient
type MockSWAPIClient struct {
	mock.Mock
}

func (m *MockSWAPIClient) SearchCharacter(ctx context.Context, name string) (*core.CharacterResult, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*core.CharacterResult), args.Error(1)
}

// MockRepository is a mock implementation of core.Repository
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) SaveSearchResult(ctx context.Context, result *core.CharacterResult) error {
	args := m.Called(ctx, result)
	return args.Error(0)
}

func (m *MockRepository) GetAllSearchResults(ctx context.Context) ([]*core.CharacterResult, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*core.CharacterResult), args.Error(1)
}

func (m *MockRepository) GetSearchResultByName(ctx context.Context, name string) (*core.CharacterResult, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*core.CharacterResult), args.Error(1)
}

// TestConvertToGraphQLResult_AllFields tests that convertToGraphQLResult correctly maps all fields
func TestConvertToGraphQLResult_AllFields(t *testing.T) {
	searchedAt := time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC)

	coreResult := &core.CharacterResult{
		ID:            "test-id-123",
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
				ReleaseDate: "1980-05-21",
			},
		},
		Vehicles: []core.Vehicle{
			{
				Name:         "Snowspeeder",
				Model:        "t-47 airspeeder",
				Manufacturer: "Incom Corporation",
			},
			{
				Name:         "X-wing",
				Model:        "T-65 X-wing",
				Manufacturer: "Incom Corporation",
			},
		},
		SearchedAt: searchedAt,
	}

	result := convertToGraphQLResult(coreResult)

	// Assert basic fields
	assert.Equal(t, "test-id-123", result.ID)
	assert.Equal(t, "Luke Skywalker", result.CharacterName)

	// Assert films
	assert.Len(t, result.Films, 2)
	assert.Equal(t, "A New Hope", result.Films[0].Title)
	assert.Equal(t, 4, result.Films[0].EpisodeID)
	assert.Equal(t, "1977-05-25", result.Films[0].ReleaseDate)
	assert.Equal(t, "The Empire Strikes Back", result.Films[1].Title)
	assert.Equal(t, 5, result.Films[1].EpisodeID)
	assert.Equal(t, "1980-05-21", result.Films[1].ReleaseDate)

	// Assert vehicles
	assert.Len(t, result.Vehicles, 2)
	assert.Equal(t, "Snowspeeder", result.Vehicles[0].Name)
	assert.Equal(t, "t-47 airspeeder", result.Vehicles[0].Model)
	assert.Equal(t, "Incom Corporation", result.Vehicles[0].Manufacturer)
	assert.Equal(t, "X-wing", result.Vehicles[1].Name)
	assert.Equal(t, "T-65 X-wing", result.Vehicles[1].Model)
	assert.Equal(t, "Incom Corporation", result.Vehicles[1].Manufacturer)

	// Assert date formatting (RFC3339 format)
	assert.Equal(t, "2024-01-15T10:30:45Z", result.SearchedAt)
}

// TestConvertToGraphQLResult_EmptyCollections tests handling of empty films and vehicles
func TestConvertToGraphQLResult_EmptyCollections(t *testing.T) {
	searchedAt := time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC)

	coreResult := &core.CharacterResult{
		ID:            "test-id-456",
		CharacterName: "Unknown Character",
		Films:         []core.Film{},
		Vehicles:      []core.Vehicle{},
		SearchedAt:    searchedAt,
	}

	result := convertToGraphQLResult(coreResult)

	assert.Equal(t, "test-id-456", result.ID)
	assert.Equal(t, "Unknown Character", result.CharacterName)
	assert.Empty(t, result.Films)
	assert.Empty(t, result.Vehicles)
	assert.Equal(t, "2024-01-15T10:30:45Z", result.SearchedAt)
}

// TestConvertToGraphQLResult_DateFormatting tests various date formats
func TestConvertToGraphQLResult_DateFormatting(t *testing.T) {
	tests := []struct {
		name     string
		input    time.Time
		expected string
	}{
		{
			name:     "UTC time",
			input:    time.Date(2024, 12, 25, 15, 30, 0, 0, time.UTC),
			expected: "2024-12-25T15:30:00Z",
		},
		{
			name:     "Time with timezone offset",
			input:    time.Date(2024, 6, 15, 8, 45, 30, 0, time.FixedZone("EST", -5*3600)),
			expected: "2024-06-15T08:45:30-05:00",
		},
		{
			name:     "Zero time",
			input:    time.Time{},
			expected: "0001-01-01T00:00:00Z",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			coreResult := &core.CharacterResult{
				ID:            "test-id",
				CharacterName: "Test Character",
				Films:         []core.Film{},
				Vehicles:      []core.Vehicle{},
				SearchedAt:    tt.input,
			}

			result := convertToGraphQLResult(coreResult)
			assert.Equal(t, tt.expected, result.SearchedAt)
		})
	}
}

// TestSaveSearchResult_Success tests successful SaveSearchResult resolver call
func TestSaveSearchResult_Success(t *testing.T) {
	mockSWAPI := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := core.NewService(mockSWAPI, mockRepo)
	resolver := NewResolver(service)
	mutationResolver := &mutationResolver{resolver}

	ctx := context.Background()
	characterName := "Luke Skywalker"
	searchedAt := time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC)

	expectedCoreResult := &core.CharacterResult{
		ID:            "saved-id-123",
		CharacterName: characterName,
		Films: []core.Film{
			{Title: "A New Hope", EpisodeID: 4, ReleaseDate: "1977-05-25"},
		},
		Vehicles: []core.Vehicle{
			{Name: "X-wing", Model: "T-65", Manufacturer: "Incom"},
		},
		SearchedAt: searchedAt,
	}

	mockSWAPI.On("SearchCharacter", ctx, characterName).Return(expectedCoreResult, nil)
	mockRepo.On("SaveSearchResult", ctx, expectedCoreResult).Return(nil)

	result, err := mutationResolver.SaveSearchResult(ctx, characterName)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "saved-id-123", result.ID)
	assert.Equal(t, characterName, result.CharacterName)
	assert.Len(t, result.Films, 1)
	assert.Len(t, result.Vehicles, 1)
	assert.Equal(t, "2024-01-15T10:30:45Z", result.SearchedAt)

	mockSWAPI.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

// TestSaveSearchResult_ServiceError tests error propagation from service
func TestSaveSearchResult_ServiceError(t *testing.T) {
	mockSWAPI := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := core.NewService(mockSWAPI, mockRepo)
	resolver := NewResolver(service)
	mutationResolver := &mutationResolver{resolver}

	ctx := context.Background()
	characterName := "Invalid Character"
	expectedError := errors.New("character not found")

	mockSWAPI.On("SearchCharacter", ctx, characterName).Return(nil, expectedError)

	result, err := mutationResolver.SaveSearchResult(ctx, characterName)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedError, err)

	mockSWAPI.AssertExpectations(t)
}

// TestSaveSearchResult_DatabaseError tests database error propagation
func TestSaveSearchResult_DatabaseError(t *testing.T) {
	mockSWAPI := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := core.NewService(mockSWAPI, mockRepo)
	resolver := NewResolver(service)
	mutationResolver := &mutationResolver{resolver}

	ctx := context.Background()
	characterName := "Luke Skywalker"
	searchedAt := time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC)
	dbError := errors.New("database connection failed")

	coreResult := &core.CharacterResult{
		ID:            "test-id",
		CharacterName: characterName,
		Films:         []core.Film{},
		Vehicles:      []core.Vehicle{},
		SearchedAt:    searchedAt,
	}

	mockSWAPI.On("SearchCharacter", ctx, characterName).Return(coreResult, nil)
	mockRepo.On("SaveSearchResult", ctx, coreResult).Return(dbError)

	result, err := mutationResolver.SaveSearchResult(ctx, characterName)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbError, err)

	mockSWAPI.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

// TestSearchCharacter_Success tests successful SearchCharacter resolver call
func TestSearchCharacter_Success(t *testing.T) {
	mockSWAPI := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := core.NewService(mockSWAPI, mockRepo)
	resolver := NewResolver(service)
	queryResolver := &queryResolver{resolver}

	ctx := context.Background()
	characterName := "Darth Vader"
	searchedAt := time.Date(2024, 2, 20, 14, 0, 0, 0, time.UTC)

	expectedCoreResult := &core.CharacterResult{
		ID:            "search-id-456",
		CharacterName: characterName,
		Films: []core.Film{
			{Title: "A New Hope", EpisodeID: 4, ReleaseDate: "1977-05-25"},
			{Title: "The Empire Strikes Back", EpisodeID: 5, ReleaseDate: "1980-05-21"},
		},
		Vehicles:   []core.Vehicle{},
		SearchedAt: searchedAt,
	}

	mockSWAPI.On("SearchCharacter", ctx, characterName).Return(expectedCoreResult, nil)

	result, err := queryResolver.SearchCharacter(ctx, characterName)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "search-id-456", result.ID)
	assert.Equal(t, characterName, result.CharacterName)
	assert.Len(t, result.Films, 2)
	assert.Empty(t, result.Vehicles)
	assert.Equal(t, "2024-02-20T14:00:00Z", result.SearchedAt)

	mockSWAPI.AssertExpectations(t)
}

// TestSearchCharacter_ServiceError tests error propagation from service
func TestSearchCharacter_ServiceError(t *testing.T) {
	mockSWAPI := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := core.NewService(mockSWAPI, mockRepo)
	resolver := NewResolver(service)
	queryResolver := &queryResolver{resolver}

	ctx := context.Background()
	characterName := "Unknown"
	apiError := errors.New("SWAPI request failed")

	mockSWAPI.On("SearchCharacter", ctx, characterName).Return(nil, apiError)

	result, err := queryResolver.SearchCharacter(ctx, characterName)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, apiError, err)

	mockSWAPI.AssertExpectations(t)
}

// TestSearchCharacter_NotFound tests character not found scenario
func TestSearchCharacter_NotFound(t *testing.T) {
	mockSWAPI := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := core.NewService(mockSWAPI, mockRepo)
	resolver := NewResolver(service)
	queryResolver := &queryResolver{resolver}

	ctx := context.Background()
	characterName := "Nonexistent Character"
	notFoundError := errors.New("character not found in SWAPI")

	mockSWAPI.On("SearchCharacter", ctx, characterName).Return(nil, notFoundError)

	result, err := queryResolver.SearchCharacter(ctx, characterName)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not found")

	mockSWAPI.AssertExpectations(t)
}

// TestGetSavedResults_Success tests successful retrieval of multiple results
func TestGetSavedResults_Success(t *testing.T) {
	mockSWAPI := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := core.NewService(mockSWAPI, mockRepo)
	resolver := NewResolver(service)
	queryResolver := &queryResolver{resolver}

	ctx := context.Background()
	searchedAt1 := time.Date(2024, 1, 10, 9, 0, 0, 0, time.UTC)
	searchedAt2 := time.Date(2024, 1, 11, 10, 0, 0, 0, time.UTC)

	expectedResults := []*core.CharacterResult{
		{
			ID:            "result-1",
			CharacterName: "Luke Skywalker",
			Films: []core.Film{
				{Title: "A New Hope", EpisodeID: 4, ReleaseDate: "1977-05-25"},
			},
			Vehicles: []core.Vehicle{
				{Name: "X-wing", Model: "T-65", Manufacturer: "Incom"},
			},
			SearchedAt: searchedAt1,
		},
		{
			ID:            "result-2",
			CharacterName: "Leia Organa",
			Films: []core.Film{
				{Title: "A New Hope", EpisodeID: 4, ReleaseDate: "1977-05-25"},
				{Title: "The Empire Strikes Back", EpisodeID: 5, ReleaseDate: "1980-05-21"},
			},
			Vehicles:   []core.Vehicle{},
			SearchedAt: searchedAt2,
		},
	}

	mockRepo.On("GetAllSearchResults", ctx).Return(expectedResults, nil)

	results, err := queryResolver.GetSavedResults(ctx)

	assert.NoError(t, err)
	assert.NotNil(t, results)
	assert.Len(t, results, 2)

	// Check first result
	assert.Equal(t, "result-1", results[0].ID)
	assert.Equal(t, "Luke Skywalker", results[0].CharacterName)
	assert.Len(t, results[0].Films, 1)
	assert.Len(t, results[0].Vehicles, 1)
	assert.Equal(t, "2024-01-10T09:00:00Z", results[0].SearchedAt)

	// Check second result
	assert.Equal(t, "result-2", results[1].ID)
	assert.Equal(t, "Leia Organa", results[1].CharacterName)
	assert.Len(t, results[1].Films, 2)
	assert.Empty(t, results[1].Vehicles)
	assert.Equal(t, "2024-01-11T10:00:00Z", results[1].SearchedAt)

	mockRepo.AssertExpectations(t)
}

// TestGetSavedResults_EmptyList tests handling of empty results list
func TestGetSavedResults_EmptyList(t *testing.T) {
	mockSWAPI := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := core.NewService(mockSWAPI, mockRepo)
	resolver := NewResolver(service)
	queryResolver := &queryResolver{resolver}

	ctx := context.Background()
	emptyResults := []*core.CharacterResult{}

	mockRepo.On("GetAllSearchResults", ctx).Return(emptyResults, nil)

	results, err := queryResolver.GetSavedResults(ctx)

	assert.NoError(t, err)
	assert.NotNil(t, results)
	assert.Empty(t, results)

	mockRepo.AssertExpectations(t)
}

// TestGetSavedResults_ServiceError tests error propagation from service
func TestGetSavedResults_ServiceError(t *testing.T) {
	mockSWAPI := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := core.NewService(mockSWAPI, mockRepo)
	resolver := NewResolver(service)
	queryResolver := &queryResolver{resolver}

	ctx := context.Background()
	dbError := errors.New("database query failed")

	mockRepo.On("GetAllSearchResults", ctx).Return(nil, dbError)

	results, err := queryResolver.GetSavedResults(ctx)

	assert.Error(t, err)
	assert.Nil(t, results)
	assert.Equal(t, dbError, err)

	mockRepo.AssertExpectations(t)
}

// TestGetSavedResults_LargeDataset tests handling of many results
func TestGetSavedResults_LargeDataset(t *testing.T) {
	mockSWAPI := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := core.NewService(mockSWAPI, mockRepo)
	resolver := NewResolver(service)
	queryResolver := &queryResolver{resolver}

	ctx := context.Background()
	searchedAt := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

	// Create 100 results
	expectedResults := make([]*core.CharacterResult, 100)
	for i := 0; i < 100; i++ {
		expectedResults[i] = &core.CharacterResult{
			ID:            "result-" + string(rune(i)),
			CharacterName: "Character " + string(rune(i)),
			Films:         []core.Film{},
			Vehicles:      []core.Vehicle{},
			SearchedAt:    searchedAt,
		}
	}

	mockRepo.On("GetAllSearchResults", ctx).Return(expectedResults, nil)

	results, err := queryResolver.GetSavedResults(ctx)

	assert.NoError(t, err)
	assert.NotNil(t, results)
	assert.Len(t, results, 100)

	mockRepo.AssertExpectations(t)
}
