package service

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
)

func (s *Service) PassWindowProgress(ctx context.Context, pass_windowID string) (domain.PassWindowProgress, error) {
	if _, err := s.repo.GetPassWindow(ctx, pass_windowID); err != nil {
		return domain.PassWindowProgress{}, err
	}
	repo, ok := s.repo.(interface {
		PassWindowProgress(context.Context, string) (domain.PassWindowProgress, error)
	})
	if !ok {
		return domain.PassWindowProgress{}, fmt.Errorf("progress repository unavailable")
	}
	return repo.PassWindowProgress(ctx, pass_windowID)
}

func (s *Service) AuditHistory(ctx context.Context, objectType, objectID string, limit int) ([]domain.AuditSummary, error) {
	repo, ok := s.repo.(interface {
		AuditHistory(context.Context, string, string, int) ([]domain.AuditSummary, error)
	})
	if !ok {
		return nil, fmt.Errorf("audit repository unavailable")
	}
	return repo.AuditHistory(ctx, objectType, objectID, limit)
}
