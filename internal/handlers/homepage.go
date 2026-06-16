package handlers

import (
	"net/http"

	"github.com/wyattprutch/gameboxd/internal/rawg"

	"log"

	"github.com/gin-gonic/gin"
)

type HomepageHandler struct {
	client *rawg.Client
}

func NewHomepageHandler(client *rawg.Client) *HomepageHandler {
	return &HomepageHandler{
		client: client,
	}
}

func (h *HomepageHandler) GetHomepage(c *gin.Context) {
	// fetch and display the banner game, top rated games, and new releases
	bannerGame, err := h.client.GetBannerGame()
	if err != nil {
		log.Printf("Banner game error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch banner game"})
		return
	}

	topRated, err := h.client.GetTopRated(20)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch top rated games"})
		return
	}

	newReleases, err := h.client.GetNewReleases(20)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch new releases"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"bannerGame":  bannerGame,
		"topRated":    topRated,
		"newReleases": newReleases,
	})

}
