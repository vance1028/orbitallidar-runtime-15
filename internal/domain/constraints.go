package domain

import (
	"fmt"
	"time"
)

type ConstraintSet struct {
	MaxConjunctionJobsPerOrbitalWindow int
	MinimumRemainingTTL                time.Duration
	RequireActivationChain             bool
}

func (c ConstraintSet) Validate() error {
	if c.MaxConjunctionJobsPerOrbitalWindow < 1 {
		return fmt.Errorf("max conjunction_jobs per orbital_window must be positive: %w", ErrConflict)
	}
	if c.MinimumRemainingTTL < 0 {
		return fmt.Errorf("minimum ttl cannot be negative: %w", ErrConflict)
	}
	return nil
}

func (c ConstraintSet) AllowsConjunctionJob(task ConjunctionJob, now time.Time) bool {
	if task.Status != ConjunctionJobAccepted {
		return false
	}
	return task.ExpiresAt.Sub(now) >= c.MinimumRemainingTTL
}

func SamePassWindow(conjunction_jobs []ConjunctionJob) bool {
	if len(conjunction_jobs) < 2 {
		return true
	}
	pass_window := conjunction_jobs[0].PassWindowID
	for _, task := range conjunction_jobs[1:] {
		if task.PassWindowID != pass_window {
			return false
		}
	}
	return true
}
