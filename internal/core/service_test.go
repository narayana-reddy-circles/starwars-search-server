package core

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockSWAPIClient struct {
	mock.Mock
}

func (m *MockSWAPIClient) SearchCharacter(ctx context.Context, name string) (*CharacterResult, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*CharacterResult), args.Error(1)
}

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) SaveSearchResult(ctx context.Context, result *CharacterResult) error {
	args := m.Called(ctx, result)
	return args.Error(0)
}

func (m *MockRepository) GetAllSearchResults(ctx context.Context) ([]*CharacterResult, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*CharacterResult), args.Error(1)
}

func (m *MockRepository) GetSearchResultByName(ctx context.Context, name string) (*CharacterResult, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*CharacterResult), args.Error(1)
}

func TestService_SearchCharacter(t *testing.T) {
	mockClient := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := NewService(mockClient, mockRepo)

	ctx := context.Background()
	expectedResult := &CharacterResult{
		CharacterName: "Darth Maul",
		Films:         []Film{{Title: "The Phantom Menace", EpisodeID: 1, ReleaseDate: "1999-05-19"}},
		Vehicles:      []Vehicle{{Name: "FC-20 speeder bike", Model: "FC-20 speeder bike", Manufacturer: "Aratech"}},
		SearchedAt:    time.Now(),
	}

	mockClient.On("SearchCharacter", ctx, "Darth Maul").Return(expectedResult, nil)

	result, err := service.SearchCharacter(ctx, "Darth Maul")

	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	mockClient.AssertExpectations(t)
}

func TestService_SearchCharacter_Error(t *testing.T) {
	mockClient := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := NewService(mockClient, mockRepo)

	ctx := context.Background()
	expectedError := errors.New("character not found")

	mockClient.On("SearchCharacter", ctx, "Unknown").Return(nil, expectedError)

	result, err := service.SearchCharacter(ctx, "Unknown")

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedError, err)
	mockClient.AssertExpectations(t)
}

func TestService_SaveSearchResult(t *testing.T) {
	mockClient := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := NewService(mockClient, mockRepo)

	ctx := context.Background()
	expectedResult := &CharacterResult{
		CharacterName: "Luke Skywalker",
		Films:         []Film{{Title: "A New Hope", EpisodeID: 4, ReleaseDate: "1977-05-25"}},
		Vehicles:      []Vehicle{},
		SearchedAt:    time.Now(),
	}

	mockClient.On("SearchCharacter", ctx, "Luke Skywalker").Return(expectedResult, nil)
	mockRepo.On("SaveSearchResult", ctx, expectedResult).Return(nil)

	result, err := service.SaveSearchResult(ctx, "Luke Skywalker")

	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestService_GetSavedResults(t *testing.T) {
	mockClient := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := NewService(mockClient, mockRepo)

	ctx := context.Background()
	expectedResults := []*CharacterResult{
		{CharacterName: "Luke Skywalker", Films: []Film{}, Vehicles: []Vehicle{}, SearchedAt: time.Now()},
		{CharacterName: "Darth Vader", Films: []Film{}, Vehicles: []Vehicle{}, SearchedAt: time.Now()},
	}

	mockRepo.On("GetAllSearchResults", ctx).Return(expectedResults, nil)

	results, err := service.GetSavedResults(ctx)

	require.NoError(t, err)
	assert.Len(t, results, 2)
	assert.Equal(t, expectedResults, results)
	mockRepo.AssertExpectations(t)
}

func TestNewService(t *testing.T) {
	mockClient := new(MockSWAPIClient)
	mockRepo := new(MockRepository)

	service := NewService(mockClient, mockRepo)

	assert.NotNil(t, service)
	assert.Equal(t, mockClient, service.swapiClient)
	assert.Equal(t, mockRepo, service.repository)
}

func TestService_GetSavedResults_Error(t *testing.T) {
	mockClient := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := NewService(mockClient, mockRepo)

	ctx := context.Background()
	expectedError := errors.New("database error")

	mockRepo.On("GetAllSearchResults", ctx).Return(nil, expectedError)

	results, err := service.GetSavedResults(ctx)

	require.Error(t, err)
	assert.Nil(t, results)
	assert.Equal(t, expectedError, err)
	mockRepo.AssertExpectations(t)
}

func TestService_SaveSearchResult_SearchError(t *testing.T) {
	mockClient := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := NewService(mockClient, mockRepo)

	ctx := context.Background()
	characterName := "Unknown Character"
	expectedError := errors.New("character not found")

	mockClient.On("SearchCharacter", ctx, characterName).Return(nil, expectedError)

	result, err := service.SaveSearchResult(ctx, characterName)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedError, err)
	mockClient.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "SaveSearchResult")
}

func TestService_SaveSearchResult_SaveError(t *testing.T) {
	mockClient := new(MockSWAPIClient)
	mockRepo := new(MockRepository)
	service := NewService(mockClient, mockRepo)

	ctx := context.Background()
	characterName := "Luke Skywalker"
	searchResult := &CharacterResult{
		ID:            "1",
		CharacterName: characterName,
		Films:         []Film{},
		Vehicles:      []Vehicle{},
		SearchedAt:    time.Now(),
	}
	expectedError := errors.New("database save error")

	mockClient.On("SearchCharacter", ctx, characterName).Return(searchResult, nil)
	mockRepo.On("SaveSearchResult", ctx, searchResult).Return(expectedError)

	result, err := service.SaveSearchResult(ctx, characterName)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedError, err)
	mockClient.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

