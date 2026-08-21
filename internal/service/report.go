package service

import (
	"context"
	"fmt"
	"time"

	"orbital-lidar-control/internal/domain"
)

func (s *Service) ComplianceReport(ctx context.Context, pass_windowID string) (domain.ComplianceReport, error) {
	if _, err := s.repo.GetPassWindow(ctx, pass_windowID); err != nil {
		return domain.ComplianceReport{}, err
	}
	repo, ok := s.repo.(interface {
		ComplianceReport(context.Context, string, time.Time) (domain.ComplianceReport, error)
	})
	if !ok {
		return domain.ComplianceReport{}, fmt.Errorf("report repository unavailable")
	}
	return repo.ComplianceReport(ctx, pass_windowID, s.now())
}

func (s *Service) PublicConjunctionJob(task domain.ConjunctionJob) map[string]any {
	return map[string]any{"id": task.ID, "task_code": domain.RedactTaskCode(task.TaskCode), "status": task.Status, "expires_at": task.ExpiresAt, "version": task.Version}
}
