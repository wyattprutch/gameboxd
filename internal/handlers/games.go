package handlers

import (
	"net/http"
	"strconv"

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
