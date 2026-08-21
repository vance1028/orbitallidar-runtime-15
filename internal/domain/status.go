package domain

import (
	"fmt"
	"time"
)

type PassWindowStatus string

const (
	PassWindowDraft     PassWindowStatus = "draft"
	PassWindowScheduled PassWindowStatus = "scheduled"
	PassWindowActive    PassWindowStatus = "active"
	PassWindowClosed    PassWindowStatus = "closed"
)

func (s PassWindowStatus) CanMoveTo(next PassWindowStatus) bool {
	switch s {
	case PassWindowDraft:
		return next == PassWindowScheduled
	case PassWindowScheduled:
		return next == PassWindowActive || next == PassWindowClosed
	case PassWindowActive:
		return next == PassWindowClosed
	default:
		return false
	}
}

type ConjunctionJobStatus string

const (
	ConjunctionJobQueued            ConjunctionJobStatus = "queued"
	ConjunctionJobCompleted         ConjunctionJobStatus = "completed"
	ConjunctionJobActivationPending ConjunctionJobStatus = "activation_pending"
	ConjunctionJobAccepted          ConjunctionJobStatus = "accepted"
	ConjunctionJobInProgress        ConjunctionJobStatus = "in_progress"
	ConjunctionJobVerified          ConjunctionJobStatus = "verified"
	ConjunctionJobRejected          ConjunctionJobStatus = "rejected"
	ConjunctionJobArchived          ConjunctionJobStatus = "archived"
)

func (s ConjunctionJobStatus) CanMoveTo(next ConjunctionJobStatus) bool {
	switch s {
	case ConjunctionJobQueued:
		return next == ConjunctionJobCompleted
	case ConjunctionJobCompleted:
		return next == ConjunctionJobActivationPending
	case ConjunctionJobActivationPending:
		return next == ConjunctionJobAccepted
	case ConjunctionJobAccepted:
		return next == ConjunctionJobInProgress
	case ConjunctionJobInProgress:
		return next == ConjunctionJobVerified || next == ConjunctionJobRejected
	case ConjunctionJobRejected:
		return next == ConjunctionJobArchived
	case ConjunctionJobVerified:
		return next == ConjunctionJobArchived
	default:
		return false
	}
}

type PassWindow struct {
	ID        string           `json:"id"`
	Code      string           `json:"code"`
	Name      string           `json:"name"`
	Status    PassWindowStatus `json:"status"`
	Timezone  string           `json:"timezone"`
	StartsAt  time.Time        `json:"starts_at"`
	EndsAt    time.Time        `json:"ends_at"`
	Version   int64            `json:"version"`
	CreatedBy string           `json:"created_by"`
}

func (p PassWindow) ValidateWindow(now time.Time) error {
	if p.EndsAt.Before(p.StartsAt) || p.EndsAt.Equal(p.StartsAt) {
		return fmt.Errorf("pass_window end must be after start: %w", ErrConflict)
	}
	if p.Timezone == "" {
		return fmt.Errorf("timezone is required: %w", ErrConflict)
	}
	if now.After(p.EndsAt) && p.Status != PassWindowClosed {
		return fmt.Errorf("pass_window window has elapsed: %w", ErrExpired)
	}
	return nil
}

type ConjunctionJob struct {
	ID               string               `json:"id"`
	PassWindowID     string               `json:"pass_window_id"`
	OrbitalStationID string               `json:"orbital_station_id"`
	TaskCode         string               `json:"task_code"`
	Status           ConjunctionJobStatus `json:"status"`
	CompletedAt      *time.Time           `json:"completed_at,omitempty"`
	AcceptedAt       *time.Time           `json:"accepted_at,omitempty"`
	ExpiresAt        time.Time            `json:"expires_at"`
	Version          int64                `json:"version"`
}

func EligibleForExecution(status ConjunctionJobStatus, expiresAt, now time.Time) bool {
	if status != ConjunctionJobAccepted {
		return false
	}
	if expiresAt.Before(now) {
		return false
	}
	return true
}

func (s ConjunctionJob) Move(next ConjunctionJobStatus, now time.Time) (ConjunctionJob, error) {
	if !s.Status.CanMoveTo(next) {
		return ConjunctionJob{}, fmt.Errorf("%s -> %s: %w", s.Status, next, ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) && next != ConjunctionJobArchived {
		return ConjunctionJob{}, fmt.Errorf("task %s expired: %w", s.TaskCode, ErrExpired)
	}
	s.Status = next
	s.Version++
	if next == ConjunctionJobCompleted {
		s.CompletedAt = &now
	}
	if next == ConjunctionJobAccepted {
		s.AcceptedAt = &now
	}
	return s, nil
}

type OrbitalWindowStatus string

const (
	OrbitalWindowQueued    OrbitalWindowStatus = "queued"
	OrbitalWindowRunning   OrbitalWindowStatus = "running"
	OrbitalWindowCompleted OrbitalWindowStatus = "completed"
	OrbitalWindowCancelled OrbitalWindowStatus = "cancelled"
)

func (s OrbitalWindowStatus) CanMoveTo(next OrbitalWindowStatus) bool {
	switch s {
	case OrbitalWindowQueued:
		return next == OrbitalWindowRunning || next == OrbitalWindowCancelled
	case OrbitalWindowRunning:
		return next == OrbitalWindowCompleted || next == OrbitalWindowCancelled
	default:
		return false
	}
}

type RangingReportStatus string

const (
	RangingReportPending  RangingReportStatus = "pending"
	RangingReportVerified RangingReportStatus = "verified"
	RangingReportRejected RangingReportStatus = "rejected"
)

func (r RangingReportStatus) Outcome(riskScore, alertThreshold float64) RangingReportStatus {
	if riskScore > alertThreshold {
		return RangingReportRejected
	}
	return RangingReportVerified
}
