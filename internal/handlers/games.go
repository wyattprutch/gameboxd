package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyattprutch/gameboxd/internal/rawg"
)

// holds dependencies for game-related handlers
type GamesHandler struct {
	RAWG *rawg.Client
}

// creates a GamesHandler with its dependencies
func NewGamesHandler(rawgClient *rawg.Client) *GamesHandler {
	return &GamesHandler{RAWG: rawgClient}
}

// search handles GET /api/games/search?q=halo
func (h *GamesHandler) Search(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing query parameter: q"})
		return
	}

	games, err := h.RAWG.SearchGames(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to search RAWG"})
		return
	}

	c.JSON(http.StatusOK, games)
}
