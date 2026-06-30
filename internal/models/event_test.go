package models

import (
	"testing"
	"time"
)

func TestGameAddedEventSatisfiesInterface(t *testing.T) {
	var e Event = GameAddedEvent{
		UserID:    1,
		GameID:    42,
		Timestamp: time.Now(),
	}

	if e.EventType() != "game_added" {
		t.Errorf("expected event type 'game_added', got %s", e.EventType())
	}
}
