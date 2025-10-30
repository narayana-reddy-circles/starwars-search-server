package core

import "time"

// CharacterResult represents a character search result
type CharacterResult struct {
	ID            string
	CharacterName string
	Films         []Film
	Vehicles      []Vehicle
	SearchedAt    time.Time
}

// Film represents a Star Wars film
type Film struct {
	Title       string
	EpisodeID   int
	ReleaseDate string
}

// Vehicle represents a Star Wars vehicle
type Vehicle struct {
	Name         string
	Model        string
	Manufacturer string
}

