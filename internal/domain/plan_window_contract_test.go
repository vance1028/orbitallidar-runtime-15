package domain

import (
	"testing"
	"time"
)

func TestCollectionRequiresAnOpenPassWindowWindow(t *testing.T) {
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	pass_window := PassWindow{Status: PassWindowActive, StartsAt: now.Add(-2 * time.Hour), EndsAt: now.Add(-time.Hour)}
	if PassWindowExecutionAllowed(pass_window, now) {
		t.Fatal("collection allowed after pass_window window ended")
	}
}
