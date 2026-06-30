package models

import "time"

// Game represents a row in the games table
type Game struct {
	ID        int       `json:"id"`
	RAWGID    int       `json:"rawg_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
