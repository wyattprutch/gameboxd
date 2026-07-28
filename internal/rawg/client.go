package rawg

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	apiKey     string
	httpClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

type NamedEntity struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type GameResult struct {
	ID              int     `json:"id"`
	Name            string  `json:"name"`
	Released        string  `json:"released"`
	BackgroundImage string  `json:"background_image"`
	Rating          float64 `json:"rating"`
}

type GameDetails struct {
	ID              int           `json:"id"`
	Name            string        `json:"name"`
	Description     string        `json:"description_raw"`
	Released        string        `json:"released"`
	BackgroundImage string        `json:"background_image"`
	Rating          float64       `json:"rating"`
	Metacritic      int           `json:"metacritic"`
	Genres          []NamedEntity `json:"genres"` // enums
	Developers      []NamedEntity `json:"developers"`
	Publishers      []NamedEntity `json:"publishers"` // structure
	Platforms       []struct {
		Platform struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"platform"`
	} `json:"platforms"`
	Ratings []struct { // ratings are a property that exists on a game, perhaps an array of ratings. review would be the parent, and it would have ratings, written, likes, etc
		ID      int     `json:"id"`
		Title   string  `json:"title"`
		Count   int     `json:"count"`
		Percent float64 `json:"percent"`
	} `json:"ratings"`
	Website string `json:"website"`
}

// event struct, when finishing a game, when playing a game, etc.

// use interfaces for flexibity, add user tests, and implement error handling. after writing core methods, add tests for each method.

// focus on funtional accuracy, JSON

// structs all completed with initial methods + tests (by next week)

func (c *Client) SearchGames(query string) ([]GameResult, error) {
	params := &SearchParams{
		Query:    query,
		PageSize: 20,
	}

	endpoint := params.ToQueryString(c.apiKey)

	resp, err := c.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch games: %w", err)
	}
	defer resp.Body.Close()

	var result PaginatedResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode game results: %w", err)
	}

	return result.Results, nil
}

// Search is the full-featured search with pagination support
func (c *Client) Search(params *SearchParams) (*PaginatedResult, error) {
	endpoint := params.ToQueryString(c.apiKey)

	resp, err := c.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	var result PaginatedResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("search decode failed: %w", err)
	}

	return &result, nil
}

func (c *Client) GetGame(gameID int) (*GameDetails, error) {
	endpoint := fmt.Sprintf(
		"https://api.rawg.io/api/games/%d?key=%s",
		gameID,
		c.apiKey,
	)

	resp, err := c.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch game details: %w", err)
	}
	defer resp.Body.Close()

	var details GameDetails
	if err := json.NewDecoder(resp.Body).Decode(&details); err != nil {
		return nil, fmt.Errorf("failed to decode game details: %w", err)
	}

	return &details, nil
}

func (c *Client) GetBannerGame() (*GameResult, error) {
	now := time.Now()
	weekAgo := now.AddDate(0, 0, -30)

	dateRange := fmt.Sprintf("%s,%s", weekAgo.Format("2006-01-02"), now.Format("2006-01-02"))

	endpoint := fmt.Sprintf(
		"https://api.rawg.io/api/games?key=%s&ordering=-added&page_size=1&dates=%s",
		c.apiKey,
		dateRange,
	)

	resp, err := c.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch banner game: %w", err)
	}
	defer resp.Body.Close()

	var results struct {
		Results []GameResult `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("failed to decode banner game: %w", err)
	}

	if len(results.Results) == 0 {
		return nil, fmt.Errorf("no banner game found")
	}

	return &results.Results[0], nil
}

func (c *Client) GetTopRated(count int) ([]GameResult, error) {
	endpoint := fmt.Sprintf(
		"https://api.rawg.io/api/games?key=%s&ordering=-rating&metacritic=80,100&page_size=%d",
		c.apiKey,
		count,
	)

	resp, err := c.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch top rated games: %w", err)
	}
	defer resp.Body.Close()

	var results struct {
		Results []GameResult `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("failed to decode top rated games: %w", err)
	}

	return results.Results, nil
}

func (c *Client) GetNewReleases(count int) ([]GameResult, error) {

	now := time.Now()
	oneYearAgo := now.AddDate(-1, 0, 0)
	dateRange := fmt.Sprintf("%s,%s", oneYearAgo.Format("2006-01-02"), now.Format("2006-01-02"))

	endpoint := fmt.Sprintf(
		"https://api.rawg.io/api/games?key=%s&ordering=-released&page_size=%d&dates=%s",
		c.apiKey,
		count,
		dateRange,
	)

	resp, err := c.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch new releases: %w", err)
	}
	defer resp.Body.Close()

	var results struct {
		Results []GameResult `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("failed to decode new releases: %w", err)
	}

	return results.Results, nil
}
