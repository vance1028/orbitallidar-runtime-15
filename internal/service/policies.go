package service

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
)

func (s *Service) Authorize(ctx context.Context, station_operatorID, action string) error {
	station_operator, err := s.LoadStationOperator(ctx, station_operatorID)
	if err != nil {
		return err
	}
	if !station_operator.Can(action) {
		return fmt.Errorf("station_operator cannot %s: %w", action, domain.ErrConflict)
	}
	return nil
}

func RequireSupervisor(ctx context.Context, s *Service, station_operatorID string) error {
	return s.Authorize(ctx, station_operatorID, "close_pass_window")
}

func RequireReviewer(ctx context.Context, s *Service, station_operatorID string) error {
	return s.Authorize(ctx, station_operatorID, "review_ranging_report")
}
