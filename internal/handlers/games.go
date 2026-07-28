package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/wyattprutch/gameboxd/internal/platform"
	"github.com/wyattprutch/gameboxd/internal/rawg"
)

type GamesHandler struct {
	RAWG     *rawg.Client
	Platform platform.Client
}

func NewGamesHandler(rawgClient *rawg.Client) *GamesHandler {
	return &GamesHandler{
		RAWG:     rawgClient,
		Platform: rawgClient,
	}
}

// search handles GET /api/games/search?q=halo
func (h *GamesHandler) Search(c *gin.Context) {
	// Read query parameters from the URL
	// e.g. /api/games/search?q=halo&page=2&genre=action
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing query parameter: q"})
		return
	}

	page := 1
	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			page = parsed
		}
	}

	pageSize := 20
	if ps := c.Query("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil {
			pageSize = parsed
		}
	}

	params := &rawg.SearchParams{
		Query:    query,
		Page:     page,
		PageSize: pageSize,
		Genre:    c.Query("genre"),
		Platform: c.Query("platform"),
		Ordering: c.Query("ordering"),
	}

	result, err := h.RAWG.Search(params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to search games"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"count":       result.Count,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": (result.Count + pageSize - 1) / pageSize,
		"results":     result.Results,
	})
}

func (h *GamesHandler) GetGame(c *gin.Context) {
	query := c.Param("id")
	gameID, err := strconv.Atoi(query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid game ID"})
		return
	}

	game, err := h.RAWG.GetGame(gameID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get game details from RAWG"})
		return
	}

	c.JSON(http.StatusOK, game)
}
