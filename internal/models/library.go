package models

import "time"

// LibraryEntry represents a row in the user_games table
// It links a user to a game with their personal status, rating, and review
type LibraryEntry struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	GameID    int       `json:"game_id"`
	Status    string    `json:"status"`
	Rating    *int      `json:"rating"`
	Review    *string   `json:"review"`
	IsSpoiler bool      `json:"is_spoiler"`
	Liked     bool      `json:"liked"`
	CreatedAt time.Time `json:"created_at"`
}

// IsRated returns true if the user has given this entry a star rating
func (e *LibraryEntry) IsRated() bool {
	return e.Rating != nil
}

// HasReview returns true if the user has written review text
func (e *LibraryEntry) HasReview() bool {
	return e.Review != nil && *e.Review != ""
}

// IsFinished returns true if the user has completed the game
func (e *LibraryEntry) IsFinished() bool {
	return e.Status == "played"
}

func (e *LibraryEntry) HasSpoilers() bool {
	return e.IsSpoiler
}
