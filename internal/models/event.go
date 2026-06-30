package models

import "time"

// Event represents something that happened in a user's library
// Different event types implement this interface
type Event interface {
	EventType() string
	OccurredAt() time.Time
}

// GameAddedEvent fires when a user adds a game to their library
type GameAddedEvent struct {
	UserID    int
	GameID    int
	Timestamp time.Time
}

func (e GameAddedEvent) EventType() string {
	return "game_added"
}

func (e GameAddedEvent) OccurredAt() time.Time {
	return e.Timestamp
}

// GameFinishedEvent fires when a user marks a game as finished
type GameFinishedEvent struct {
	UserID    int
	GameID    int
	Timestamp time.Time
}

func (e GameFinishedEvent) EventType() string {
	return "game_finished"
}

func (e GameFinishedEvent) OccurredAt() time.Time {
	return e.Timestamp
}
