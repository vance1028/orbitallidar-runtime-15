package domain

import (
	"fmt"
	"strings"
	"time"
)

type ConjunctionIncidentStatus string

const (
	ConjunctionIncidentOpen       ConjunctionIncidentStatus = "open"
	ConjunctionIncidentInProgress ConjunctionIncidentStatus = "in_progress"
	ConjunctionIncidentClosed     ConjunctionIncidentStatus = "closed"
)

type ConjunctionIncident struct {
	ID               string
	ConjunctionJobID string
	Kind             string
	Status           ConjunctionIncidentStatus
	Reason           string
	DueAt            time.Time
	ClosedAt         *time.Time
}

func (d ConjunctionIncident) Validate(now time.Time) error {
	if d.ConjunctionJobID == "" || strings.TrimSpace(d.Kind) == "" || strings.TrimSpace(d.Reason) == "" {
		return fmt.Errorf("safety_alert fields are required: %w", ErrConflict)
	}
	switch d.Kind {
	case "reassess", "repeat_orbital_station", "safety_adjustment", "close_record":
	default:
		return fmt.Errorf("safety_alert kind is invalid: %w", ErrConflict)
	}
	if d.DueAt.Before(now.Add(-24 * time.Hour)) {
		return fmt.Errorf("safety_alert due time is too old: %w", ErrConflict)
	}
	if d.Status == ConjunctionIncidentClosed && d.ClosedAt == nil {
		return fmt.Errorf("closed safety_alert needs closed_at: %w", ErrConflict)
	}
	return nil
}

func (d ConjunctionIncident) IsDue(now time.Time) bool {
	return d.Status != ConjunctionIncidentClosed && !d.DueAt.After(now)
}
