package domain

import (
	"fmt"
	"strings"
)

type OrbitalWindow struct {
	ID              string
	Code            string
	Status          OrbitalWindowStatus
	Method          string
	Capacity        int
	ConjunctionJobs []string
	Version         int64
}

func (b OrbitalWindow) Validate() error {
	if strings.TrimSpace(b.Code) == "" || strings.TrimSpace(b.Method) == "" {
		return fmt.Errorf("orbital_station round code and method are required: %w", ErrConflict)
	}
	if b.Capacity < 1 {
		return fmt.Errorf("orbital_station round capacity must be positive: %w", ErrConflict)
	}
	if len(b.ConjunctionJobs) > b.Capacity {
		return ErrCapacityExceeded
	}
	return nil
}

func (b OrbitalWindow) AddConjunctionJobs(ids []string) (OrbitalWindow, error) {
	seen := make(map[string]struct{}, len(b.ConjunctionJobs))
	for _, id := range b.ConjunctionJobs {
		seen[id] = struct{}{}
	}
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return OrbitalWindow{}, fmt.Errorf("task id is empty: %w", ErrConflict)
		}
		if _, exists := seen[id]; exists {
			return OrbitalWindow{}, fmt.Errorf("duplicate task in orbital_station round: %w", ErrConflict)
		}
		seen[id] = struct{}{}
	}
	if len(b.ConjunctionJobs)+len(ids) > b.Capacity {
		return OrbitalWindow{}, ErrCapacityExceeded
	}
	b.ConjunctionJobs = append(append([]string(nil), b.ConjunctionJobs...), ids...)
	return b, nil
}
