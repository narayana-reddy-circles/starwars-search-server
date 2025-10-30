package graphql

type CharacterResult struct {
	ID            string     `json:"id"`
	CharacterName string     `json:"characterName"`
	Films         []*Film    `json:"films"`
	Vehicles      []*Vehicle `json:"vehicles"`
	SearchedAt    string     `json:"searchedAt"`
}

type Film struct {
	Title       string `json:"title"`
	EpisodeID   int    `json:"episodeId"`
	ReleaseDate string `json:"releaseDate"`
}

type Mutation struct {
}

type Query struct {
}

type Vehicle struct {
	Name         string `json:"name"`
	Model        string `json:"model"`
	Manufacturer string `json:"manufacturer"`
}
