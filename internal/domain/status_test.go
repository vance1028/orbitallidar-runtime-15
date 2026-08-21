package domain

import (
	"errors"
	"testing"
	"time"
)

func TestPassWindowTransitions(t *testing.T) {
	cases := []struct {
		from, to PassWindowStatus
		want     bool
	}{
		{PassWindowDraft, PassWindowScheduled, true},
		{PassWindowScheduled, PassWindowActive, true},
		{PassWindowActive, PassWindowClosed, true},
		{PassWindowDraft, PassWindowActive, false},
		{PassWindowClosed, PassWindowDraft, false},
	}
	for _, tc := range cases {
		if got := tc.from.CanMoveTo(tc.to); got != tc.want {
			t.Errorf("%s -> %s = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestConjunctionJobMoveSetsTimestampsAndVersion(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	task := ConjunctionJob{ID: "s1", TaskCode: "S-1", Status: ConjunctionJobQueued, ExpiresAt: now.Add(time.Hour), Version: 3}
	updated, err := task.Move(ConjunctionJobCompleted, now)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != ConjunctionJobCompleted || updated.Version != 4 || updated.CompletedAt == nil || !updated.CompletedAt.Equal(now) {
		t.Fatalf("unexpected collected task: %+v", updated)
	}
}

func TestConjunctionJobRejectsInvalidMoveAndExpiredConjunctionJob(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	task := ConjunctionJob{TaskCode: "S-1", Status: ConjunctionJobQueued, ExpiresAt: now.Add(-time.Minute), Version: 1}
	if _, err := task.Move(ConjunctionJobAccepted, now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("invalid transition error = %v", err)
	}
	task.Status = ConjunctionJobCompleted
	if _, err := task.Move(ConjunctionJobActivationPending, now); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired error = %v", err)
	}
}

func TestRangingReportOutcomeUsesInclusiveThreshold(t *testing.T) {
	if RangingReportVerified != RangingReportStatus("verified") {
		t.Fatal("approved value changed")
	}
	if RangingReportStatus(RangingReportVerified).Outcome(10, 10) != RangingReportVerified {
		t.Fatal("value at limit should be approved")
	}
	if RangingReportStatus(RangingReportVerified).Outcome(10.01, 10) != RangingReportRejected {
		t.Fatal("value over limit should be rejected")
	}
}
