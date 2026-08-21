package domain

import (
	"fmt"
	"strings"
	"time"
)

type ConjunctionJobRequest struct {
	PassWindowID     string
	OrbitalStationID string
	TaskCode         string
	ExpiresAt        time.Time
}

type BulkItemResult struct {
	Index            int    `json:"index"`
	TaskCode         string `json:"task_code"`
	ConjunctionJobID string `json:"conjunction_job_id,omitempty"`
	Error            string `json:"error,omitempty"`
}

func (r ConjunctionJobRequest) Validate(now time.Time) error {
	if strings.TrimSpace(r.PassWindowID) == "" || strings.TrimSpace(r.OrbitalStationID) == "" || strings.TrimSpace(r.TaskCode) == "" {
		return fmt.Errorf("task pass_window, orbital_station and code are required: %w", ErrConflict)
	}
	if r.ExpiresAt.Before(now) {
		return ErrExpired
	}
	return nil
}

func ValidateBulkRequests(requests []ConjunctionJobRequest, now time.Time) error {
	seen := make(map[string]struct{}, len(requests))
	for _, request := range requests {
		if err := request.Validate(now); err != nil {
			return err
		}
		if _, ok := seen[request.TaskCode]; ok {
			return fmt.Errorf("duplicate external code %s: %w", request.TaskCode, ErrConflict)
		}
		seen[request.TaskCode] = struct{}{}
	}
	return nil
}
