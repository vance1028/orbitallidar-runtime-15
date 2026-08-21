package service

import (
	"errors"
	"testing"
	"time"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
)

func TestAuthorizeRequiresRepositoryAndPerpass_window(t *testing.T) {
	svc := New(nil)
	if err := svc.Authorize(t.Context(), "station_operator", "complete"); err == nil {
		t.Fatal("authorization succeeded without repository")
	}
}

func TestOpenConjunctionIncidentRejectsOldDueTime(t *testing.T) {
	svc := New(nil).WithClock(func() time.Time { return time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC) })
	_, err := svc.OpenConjunctionIncident(t.Context(), RequestMeta{}, repository.ConjunctionIncidentInput{ConjunctionJobID: "s1", Kind: "reassess", Reason: "bad", DueAt: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestValidateBulkForOrbitalStationRejectsMixedOrbitalStations(t *testing.T) {
	svc := New(nil).WithClock(time.Now)
	requests := []domain.ConjunctionJobRequest{{PassWindowID: "p", OrbitalStationID: "s1", TaskCode: "S-1", ExpiresAt: time.Now().Add(time.Hour)}, {PassWindowID: "p", OrbitalStationID: "s2", TaskCode: "S-2", ExpiresAt: time.Now().Add(time.Hour)}}
	if err := svc.ValidateBulkForOrbitalStation(requests, "s1"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}
