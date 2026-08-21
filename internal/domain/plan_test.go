package domain

import (
	"errors"
	"testing"
	"time"
)

func TestPassWindowWindowValidation(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	valid := PassWindow{Timezone: "Asia/Shanghai", StartsAt: now, EndsAt: now.Add(time.Hour), Status: PassWindowDraft}
	if err := valid.ValidateWindow(now); err != nil {
		t.Fatal(err)
	}
	invalid := valid
	invalid.EndsAt = invalid.StartsAt
	if err := invalid.ValidateWindow(now); !errors.Is(err, ErrConflict) {
		t.Fatalf("equal window error = %v", err)
	}
	late := valid
	late.Status = PassWindowScheduled
	if err := late.ValidateWindow(now.Add(2 * time.Hour)); !errors.Is(err, ErrExpired) {
		t.Fatalf("late window error = %v", err)
	}
}

func TestPassWindowCollectionWindow(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	p := PassWindow{Status: PassWindowActive, StartsAt: start, EndsAt: start.Add(time.Hour)}
	if !p.CanExecuteAt(start) {
		t.Fatal("start boundary should be included")
	}
	if p.CanExecuteAt(start.Add(time.Hour)) {
		t.Fatal("end boundary should be excluded")
	}
	if p.RemainingWindow(start.Add(30*time.Minute)) != 30*time.Minute {
		t.Fatal("remaining window mismatch")
	}
	if p.RemainingWindow(start.Add(2*time.Hour)) != 0 {
		t.Fatal("expired window should be zero")
	}
}

func TestOrbitalStationValidation(t *testing.T) {
	orbital_station := OrbitalStation{Code: "S-1", AirspaceLane: "A-101", RequiredSuccesses: 2}
	if err := orbital_station.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []OrbitalStation{{AirspaceLane: "x", RequiredSuccesses: 1}, {Code: "x", RequiredSuccesses: 0}, {Code: "x", AirspaceLane: "x", RequiredSuccesses: 2, Completed: 3}} {
		if err := invalid.Validate(); !errors.Is(err, ErrConflict) {
			t.Fatalf("invalid orbital_station error = %v", err)
		}
	}
}
