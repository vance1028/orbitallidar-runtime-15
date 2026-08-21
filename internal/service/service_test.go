package service

import (
	"errors"
	"testing"
	"time"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
)

func TestCreateOrbitalWindowRejectsEmptyAndOversizedRequestsBeforePersistence(t *testing.T) {
	svc := New(nil)
	if _, err := svc.CreateOrbitalWindow(t.Context(), RequestMeta{}, repository.OrbitalWindowInput{Code: "B", Method: "m", Capacity: 1}, nil); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("empty orbital_window error = %v", err)
	}
	if _, err := svc.CreateOrbitalWindow(t.Context(), RequestMeta{}, repository.OrbitalWindowInput{Code: "B", Method: "m", Capacity: 1}, []string{"a", "b"}); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("oversized orbital_window error = %v", err)
	}
}

func TestCreatePassWindowRejectsMissingOrbitalStationsBeforeTransaction(t *testing.T) {
	svc := New(nil)
	now := time.Now().UTC()
	_, err := svc.CreatePassWindow(t.Context(), RequestMeta{}, CreatePassWindowRequest{Code: "P", Name: "PassWindow", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: "station_operator", OrbitalStations: nil})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("missing orbital_stations error = %v", err)
	}
}

func TestReviewRangingReportRejectsInvalidConjunctionJobVersion(t *testing.T) {
	if domain.ConjunctionJobStatus("in_progress").CanMoveTo(domain.ConjunctionJobRejected) == false {
		t.Fatal("in-progress orbital_station should support rejection")
	}
	if domain.ConjunctionJobStatus("queued").CanMoveTo(domain.ConjunctionJobRejected) {
		t.Fatal("queued task cannot be rejected")
	}
}
