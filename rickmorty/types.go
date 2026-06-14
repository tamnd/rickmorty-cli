package rickmorty

// Character is one entry from the Rick and Morty character list.
type Character struct {
	Rank     int    `json:"rank"`
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Status   string `json:"status"` // "Alive", "Dead", "unknown"
	Species  string `json:"species"`
	Gender   string `json:"gender"`
	Origin   string `json:"origin"`   // origin.name
	Location string `json:"location"` // location.name
	Episodes int    `json:"episodes"` // len(episode array)
	URL      string `json:"url"`      // rickandmortyapi.com/api/character/{id}
}

// Episode is one entry from the Rick and Morty episode list.
type Episode struct {
	Rank       int    `json:"rank"`
	ID         int    `json:"id"`
	Name       string `json:"name"`
	AirDate    string `json:"air_date"`
	Episode    string `json:"episode"`    // e.g. "S01E01"
	Characters int    `json:"characters"` // count of character URLs
	URL        string `json:"url"`
}

// Location is one entry from the Rick and Morty location list.
type Location struct {
	Rank      int    `json:"rank"`
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`      // e.g. "Planet", "Space station"
	Dimension string `json:"dimension"` // e.g. "Dimension C-137"
	Residents int    `json:"residents"` // count
	URL       string `json:"url"`
}

// --- unexported wire types for JSON decode ---

type apiRef struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type apiInfo struct {
	Count int    `json:"count"`
	Pages int    `json:"pages"`
	Next  string `json:"next"`
	Prev  string `json:"prev"`
}

type apiCharacter struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Status   string   `json:"status"`
	Species  string   `json:"species"`
	Gender   string   `json:"gender"`
	Origin   apiRef   `json:"origin"`
	Location apiRef   `json:"location"`
	Episode  []string `json:"episode"`
	URL      string   `json:"url"`
}

type apiEpisode struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	AirDate    string   `json:"air_date"`
	Episode    string   `json:"episode"`
	Characters []string `json:"characters"`
	URL        string   `json:"url"`
}

type apiLocation struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Dimension string   `json:"dimension"`
	Residents []string `json:"residents"`
	URL       string   `json:"url"`
}

type charPage struct {
	Info    apiInfo        `json:"info"`
	Results []apiCharacter `json:"results"`
}

type episodePage struct {
	Info    apiInfo      `json:"info"`
	Results []apiEpisode `json:"results"`
}

type locationPage struct {
	Info    apiInfo       `json:"info"`
	Results []apiLocation `json:"results"`
}
