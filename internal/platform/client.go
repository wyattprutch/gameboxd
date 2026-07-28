package platform

import "github.com/wyattprutch/gameboxd/internal/rawg"

type Client interface {
	SearchGames(query string) ([]rawg.GameResult, error)
	GetGame(id int) (*rawg.GameDetails, error)
	GetBannerGame() (*rawg.GameResult, error)
	GetTopRated(count int) ([]rawg.GameResult, error)
	GetNewReleases(count int) ([]rawg.GameResult, error)
}
