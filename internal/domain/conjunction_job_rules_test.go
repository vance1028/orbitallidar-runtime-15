package domain

import (
	"errors"
	"testing"
	"time"
)

func TestActivationValidation(t *testing.T) {
	c := Activation{ConjunctionJobID: "s1", To: "station_operator-2", Location: "lab", RecordedAt: time.Now().UTC()}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Activation{ConjunctionJobID: "s1"}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("missing activation fields = %v", err)
	}
}

func TestConjunctionJobInProgressRequiresAcceptedAndUnexpired(t *testing.T) {
	now := time.Now().UTC()
	s := ConjunctionJob{Status: ConjunctionJobAccepted, ExpiresAt: now.Add(time.Hour)}
	if err := s.CanBePerformed(now); err != nil {
		t.Fatal(err)
	}
	s.Status = ConjunctionJobCompleted
	if err := s.CanBePerformed(now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("status error = %v", err)
	}
	s.Status = ConjunctionJobAccepted
	if err := s.CanBePerformed(now.Add(2 * time.Hour)); !errors.Is(err, ErrExpired) {
		t.Fatalf("expiry error = %v", err)
	}
}

func TestRangingReportDecisionRejectsNegativeLimit(t *testing.T) {
	status, err := RangingReportDecision(1, 2)
	if err != nil || status != RangingReportVerified {
		t.Fatalf("decision = %s, %v", status, err)
	}
	if _, err := RangingReportDecision(1, -1); !errors.Is(err, ErrConflict) {
		t.Fatalf("negative limit error = %v", err)
	}
}
