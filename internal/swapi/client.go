package swapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/narayan/starwars-search-server/internal/core"
)

const (
	baseURL        = "https://swapi.dev/api"
	requestTimeout = 10 * time.Second
)

// Client is a client for the Star Wars API
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// NewClient creates a new SWAPI client
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: requestTimeout,
		},
		baseURL: baseURL,
	}
}

// SearchCharacter searches for a character by name and returns their details
func (c *Client) SearchCharacter(ctx context.Context, name string) (*core.CharacterResult, error) {
	// Search for people
	searchURL := fmt.Sprintf("%s/people/?search=%s", c.baseURL, url.QueryEscape(name))

	var peopleResponse PeopleSearchResponse
	if err := c.get(ctx, searchURL, &peopleResponse); err != nil {
		return nil, fmt.Errorf("failed to search people: %w", err)
	}

	if len(peopleResponse.Results) == 0 {
		return nil, fmt.Errorf("character not found: %s", name)
	}

	// Get the first matching character
	person := peopleResponse.Results[0]

	// Fetch films and vehicles concurrently
	var films []core.Film
	var vehicles []core.Vehicle
	var wg sync.WaitGroup
	var filmErr, vehicleErr error

	wg.Add(2)

	// Fetch films
	go func() {
		defer wg.Done()
		films, filmErr = c.fetchFilms(ctx, person.Films)
	}()

	// Fetch vehicles
	go func() {
		defer wg.Done()
		vehicles, vehicleErr = c.fetchVehicles(ctx, person.Vehicles)
	}()

	wg.Wait()

	if filmErr != nil {
		return nil, fmt.Errorf("failed to fetch films: %w", filmErr)
	}
	if vehicleErr != nil {
		return nil, fmt.Errorf("failed to fetch vehicles: %w", vehicleErr)
	}

	result := &core.CharacterResult{
		CharacterName: person.Name,
		Films:         films,
		Vehicles:      vehicles,
		SearchedAt:    time.Now(),
	}

	return result, nil
}

// fetchFilms fetches multiple films concurrently
func (c *Client) fetchFilms(ctx context.Context, filmURLs []string) ([]core.Film, error) {
	if len(filmURLs) == 0 {
		return []core.Film{}, nil
	}

	films := make([]core.Film, len(filmURLs))
	errChan := make(chan error, len(filmURLs))
	var wg sync.WaitGroup

	for i, filmURL := range filmURLs {
		wg.Add(1)
		go func(idx int, url string) {
			defer wg.Done()

			var filmResponse FilmResponse
			if err := c.get(ctx, url, &filmResponse); err != nil {
				errChan <- fmt.Errorf("failed to fetch film %s: %w", url, err)
				return
			}

			films[idx] = core.Film{
				Title:       filmResponse.Title,
				EpisodeID:   filmResponse.EpisodeID,
				ReleaseDate: filmResponse.ReleaseDate,
			}
		}(i, filmURL)
	}

	wg.Wait()
	close(errChan)

	// Check if there were any errors
	if len(errChan) > 0 {
		return nil, <-errChan
	}

	return films, nil
}

// fetchVehicles fetches multiple vehicles concurrently
func (c *Client) fetchVehicles(ctx context.Context, vehicleURLs []string) ([]core.Vehicle, error) {
	if len(vehicleURLs) == 0 {
		return []core.Vehicle{}, nil
	}

	vehicles := make([]core.Vehicle, len(vehicleURLs))
	errChan := make(chan error, len(vehicleURLs))
	var wg sync.WaitGroup

	for i, vehicleURL := range vehicleURLs {
		wg.Add(1)
		go func(idx int, url string) {
			defer wg.Done()

			var vehicleResponse VehicleResponse
			if err := c.get(ctx, url, &vehicleResponse); err != nil {
				errChan <- fmt.Errorf("failed to fetch vehicle %s: %w", url, err)
				return
			}

			vehicles[idx] = core.Vehicle{
				Name:         vehicleResponse.Name,
				Model:        vehicleResponse.Model,
				Manufacturer: vehicleResponse.Manufacturer,
			}
		}(i, vehicleURL)
	}

	wg.Wait()
	close(errChan)

	// Check if there were any errors
	if len(errChan) > 0 {
		return nil, <-errChan
	}

	return vehicles, nil
}

// get performs a GET request and decodes the JSON response
func (c *Client) get(ctx context.Context, url string, target interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	return nil
}
