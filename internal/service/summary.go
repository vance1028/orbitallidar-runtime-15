package service

import (
	"context"
	"fmt"
	"time"

	"orbital-lidar-control/internal/domain"
)

type Summary struct {
	PassWindow domain.PassWindow
	Progress   domain.PassWindowProgress
	Counts     any
}

func (s *Service) PassWindowSummary(ctx context.Context, pass_windowID string) (Summary, error) {
	pass_window, err := s.repo.GetPassWindow(ctx, pass_windowID)
	if err != nil {
		return Summary{}, err
	}
	progress, err := s.PassWindowProgress(ctx, pass_windowID)
	if err != nil {
		return Summary{}, fmt.Errorf("summary progress: %w", err)
	}
	return Summary{PassWindow: pass_window, Progress: progress, Counts: progress}, nil
}

func (s *Service) ExpiringConjunctionJobs(ctx context.Context, beforeUnix int64, limit int) ([]domain.ConjunctionJob, error) {
	repo, ok := s.repo.(interface {
		ExpiringConjunctionJobs(context.Context, time.Time, int) ([]domain.ConjunctionJob, error)
	})
	if !ok {
		return nil, fmt.Errorf("task query repository unavailable")
	}
	return repo.ExpiringConjunctionJobs(ctx, time.Unix(beforeUnix, 0).UTC(), limit)
}
