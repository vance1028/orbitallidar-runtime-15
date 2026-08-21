package domain

import (
	"fmt"
	"strings"
	"time"
)

type OrbitalStation struct {
	ID                string `json:"id"`
	PassWindowID      string `json:"pass_window_id"`
	Code              string `json:"code"`
	AirspaceLane      string `json:"airspace_lane"`
	RequiredSuccesses int    `json:"required_successes"`
	Completed         int    `json:"completed_installs"`
}

func (s OrbitalStation) Validate() error {
	if strings.TrimSpace(s.Code) == "" || strings.TrimSpace(s.AirspaceLane) == "" {
		return fmt.Errorf("orbital_station code and airspace_lane are required: %w", ErrConflict)
	}
	if s.RequiredSuccesses < 1 {
		return fmt.Errorf("orbital_station requires at least one task: %w", ErrConflict)
	}
	if s.Completed < 0 || s.Completed > s.RequiredSuccesses {
		return fmt.Errorf("orbital_station completed task count is invalid: %w", ErrConflict)
	}
	return nil
}

func PassWindowExecutionAllowed(pass_window PassWindow, now time.Time) bool {
	if pass_window.Status != PassWindowActive {
		return false
	}
	if now.Before(pass_window.StartsAt) {
		return false
	}
	return now.Before(pass_window.EndsAt)
}

func (p PassWindow) CanExecuteAt(now time.Time) bool {
	return p.Status == PassWindowActive && !now.Before(p.StartsAt) && now.Before(p.EndsAt)
}

func (p PassWindow) RemainingWindow(now time.Time) time.Duration {
	if now.After(p.EndsAt) {
		return 0
	}
	return p.EndsAt.Sub(now)
}

func (p PassWindow) Summary() map[string]any {
	return map[string]any{"id": p.ID, "code": p.Code, "status": p.Status, "timezone": p.Timezone, "starts_at": p.StartsAt, "ends_at": p.EndsAt, "version": p.Version}
}
