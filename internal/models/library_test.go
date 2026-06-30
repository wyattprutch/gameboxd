package models

import "testing"

func TestIsRated(t *testing.T) {
	rating := 8
	entry := LibraryEntry{Rating: &rating}
	if !entry.IsRated() {
		t.Error("expected IsRated to return true when Rating is set")
	}

	entryNoRating := LibraryEntry{}
	if entryNoRating.IsRated() {
		t.Error("expected IsRated to return false when Rating is nil")
	}
}

func TestHasReview(t *testing.T) {
	review := "Great game"
	entry := LibraryEntry{Review: &review}
	if !entry.HasReview() {
		t.Error("expected HasReview to return true when Review is set")
	}

	entryNoReview := LibraryEntry{}
	if entryNoReview.HasReview() {
		t.Error("expected HasReview to return false when Review is nil")
	}
}

func TestIsFinished(t *testing.T) {
	entry := LibraryEntry{Status: "played"}
	if !entry.IsFinished() {
		t.Error("expected IsFinished to return true when status is played")
	}

	entryNotFinished := LibraryEntry{Status: "playing"}
	if entryNotFinished.IsFinished() {
		t.Error("expected IsFinished to return false when status is playing")
	}
}

func TestHasSpoilers(t *testing.T) {
	entry := LibraryEntry{IsSpoiler: true}
	if !entry.HasSpoilers() {
		t.Error("expected HasSpoilers to return true when IsSpoiler is true")
	}

	entryNoSpoiler := LibraryEntry{IsSpoiler: false}
	if entryNoSpoiler.HasSpoilers() {
		t.Error("expected HasSpoilers to return false when IsSpoiler is false")
	}
}
