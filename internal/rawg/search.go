package rawg

import (
	"fmt"
	"net/url"
)

// the client translates these into RAWG-specific query parameters
type SearchParams struct {
	Query    string
	Page     int
	PageSize int
	Ordering string
	Genre    string
	Platform string
}

type PaginatedResult struct {
	Count    int          `json:"count"`
	Next     *string      `json:"next"`
	Previous *string      `json:"previous"`
	Results  []GameResult `json:"results"`
}

// ToQueryString converts SearchParams into a RAWG-compatible query string
func (p *SearchParams) ToQueryString(apiKey string) string {
	params := url.Values{}
	params.Set("key", apiKey)

	if p.Query != "" {
		params.Set("search", p.Query)
	}
	if p.Page > 0 {
		params.Set("page", fmt.Sprintf("%d", p.Page))
	}
	if p.PageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", p.PageSize))
	} else {
		params.Set("page_size", "20") // sensible default
	}
	if p.Ordering != "" {
		params.Set("ordering", p.Ordering)
	}
	if p.Genre != "" {
		params.Set("genres", p.Genre)
	}
	if p.Platform != "" {
		params.Set("platforms", p.Platform)
	}

	return "https://api.rawg.io/api/games?" + params.Encode()
}
