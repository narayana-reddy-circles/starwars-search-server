package swapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_SearchCharacter(t *testing.T) {
	// Create a mock server
	var serverURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/people/":
			// Return search results
			response := PeopleSearchResponse{
				Count: 1,
				Results: []PersonResult{
					{
						Name:     "Darth Maul",
						Films:    []string{serverURL + "/films/4/"},
						Vehicles: []string{serverURL + "/vehicles/42/"},
					},
				},
			}
			json.NewEncoder(w).Encode(response)

		case "/films/4/":
			// Return film data
			response := FilmResponse{
				Title:       "The Phantom Menace",
				EpisodeID:   1,
				ReleaseDate: "1999-05-19",
			}
			json.NewEncoder(w).Encode(response)

		case "/vehicles/42/":
			// Return vehicle data
			response := VehicleResponse{
				Name:         "FC-20 speeder bike",
				Model:        "FC-20 speeder bike",
				Manufacturer: "Aratech Repulsor Company",
			}
			json.NewEncoder(w).Encode(response)

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	serverURL = server.URL

	// Create client with test server URL
	client := &Client{
		httpClient: &http.Client{},
		baseURL:    server.URL,
	}

	// Test search
	ctx := context.Background()
	result, err := client.SearchCharacter(ctx, "Darth Maul")

	require.NoError(t, err)
	assert.Equal(t, "Darth Maul", result.CharacterName)
	assert.Len(t, result.Films, 1)
	assert.Equal(t, "The Phantom Menace", result.Films[0].Title)
	assert.Equal(t, 1, result.Films[0].EpisodeID)
	assert.Len(t, result.Vehicles, 1)
	assert.Equal(t, "FC-20 speeder bike", result.Vehicles[0].Name)
	assert.Equal(t, "FC-20 speeder bike", result.Vehicles[0].Model)
}

func TestClient_SearchCharacter_NotFound(t *testing.T) {
	// Create a mock server that returns no results
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := PeopleSearchResponse{
			Count:   0,
			Results: []PersonResult{},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Create client with test server URL
	client := &Client{
		httpClient: &http.Client{},
		baseURL:    server.URL,
	}

	// Test search
	ctx := context.Background()
	_, err := client.SearchCharacter(ctx, "NonExistentCharacter")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "character not found")
}

func TestClient_SearchCharacter_MultipleFilmsAndVehicles(t *testing.T) {
	// Create a mock server that returns a character with multiple films and vehicles
	var serverURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/people/":
			// Return search results for Luke Skywalker
			response := PeopleSearchResponse{
				Count: 1,
				Results: []PersonResult{
					{
						Name: "Luke Skywalker",
						Films: []string{
							serverURL + "/films/1/",
							serverURL + "/films/2/",
							serverURL + "/films/3/",
						},
						Vehicles: []string{
							serverURL + "/vehicles/14/",
							serverURL + "/vehicles/30/",
						},
					},
				},
			}
			json.NewEncoder(w).Encode(response)

		case "/films/1/":
			response := FilmResponse{
				Title:       "A New Hope",
				EpisodeID:   4,
				ReleaseDate: "1977-05-25",
			}
			json.NewEncoder(w).Encode(response)

		case "/films/2/":
			response := FilmResponse{
				Title:       "The Empire Strikes Back",
				EpisodeID:   5,
				ReleaseDate: "1980-05-17",
			}
			json.NewEncoder(w).Encode(response)

		case "/films/3/":
			response := FilmResponse{
				Title:       "Return of the Jedi",
				EpisodeID:   6,
				ReleaseDate: "1983-05-25",
			}
			json.NewEncoder(w).Encode(response)

		case "/vehicles/14/":
			response := VehicleResponse{
				Name:         "Snowspeeder",
				Model:        "t-47 airspeeder",
				Manufacturer: "Incom corporation",
			}
			json.NewEncoder(w).Encode(response)

		case "/vehicles/30/":
			response := VehicleResponse{
				Name:         "Imperial Speeder Bike",
				Model:        "74-Z speeder bike",
				Manufacturer: "Aratech Repulsor Company",
			}
			json.NewEncoder(w).Encode(response)

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	serverURL = server.URL

	// Create client with test server URL
	client := &Client{
		httpClient: &http.Client{},
		baseURL:    server.URL,
	}

	// Test search
	ctx := context.Background()
	result, err := client.SearchCharacter(ctx, "Luke Skywalker")

	require.NoError(t, err)
	assert.Equal(t, "Luke Skywalker", result.CharacterName)

	// Verify films
	require.Len(t, result.Films, 3)
	assert.Equal(t, "A New Hope", result.Films[0].Title)
	assert.Equal(t, 4, result.Films[0].EpisodeID)
	assert.Equal(t, "The Empire Strikes Back", result.Films[1].Title)
	assert.Equal(t, 5, result.Films[1].EpisodeID)
	assert.Equal(t, "Return of the Jedi", result.Films[2].Title)
	assert.Equal(t, 6, result.Films[2].EpisodeID)

	// Verify vehicles
	require.Len(t, result.Vehicles, 2)
	assert.Equal(t, "Snowspeeder", result.Vehicles[0].Name)
	assert.Equal(t, "t-47 airspeeder", result.Vehicles[0].Model)
	assert.Equal(t, "Incom corporation", result.Vehicles[0].Manufacturer)
	assert.Equal(t, "Imperial Speeder Bike", result.Vehicles[1].Name)
	assert.Equal(t, "74-Z speeder bike", result.Vehicles[1].Model)

	// Verify SearchedAt is set
	assert.False(t, result.SearchedAt.IsZero())
}

func TestClient_SearchCharacter_NoFilmsOrVehicles(t *testing.T) {
	// Create a mock server for a character with no films or vehicles
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := PeopleSearchResponse{
			Count: 1,
			Results: []PersonResult{
				{
					Name:     "Unknown Character",
					Films:    []string{},
					Vehicles: []string{},
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Create client with test server URL
	client := &Client{
		httpClient: &http.Client{},
		baseURL:    server.URL,
	}

	// Test search
	ctx := context.Background()
	result, err := client.SearchCharacter(ctx, "Unknown Character")

	require.NoError(t, err)
	assert.Equal(t, "Unknown Character", result.CharacterName)
	assert.Empty(t, result.Films)
	assert.Empty(t, result.Vehicles)
	assert.False(t, result.SearchedAt.IsZero())
}

func TestClient_SearchCharacter_ServerError(t *testing.T) {
	// Create a mock server that returns an error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()

	// Create client with test server URL
	client := &Client{
		httpClient: &http.Client{},
		baseURL:    server.URL,
	}

	// Test search
	ctx := context.Background()
	_, err := client.SearchCharacter(ctx, "Any Character")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to search people")
}

