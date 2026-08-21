package service

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
)

func (s *Service) CreateConjunctionJobsBulk(ctx context.Context, meta RequestMeta, requests []domain.ConjunctionJobRequest) ([]domain.BulkItemResult, error) {
	now := s.now()
	if len(requests) == 0 {
		return nil, fmt.Errorf("at least one task is required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBulkRequests(requests, now); err != nil {
		return nil, err
	}
	inputs := make([]repository.ConjunctionJobInput, len(requests))
	for i, request := range requests {
		inputs[i] = repository.ConjunctionJobInput{PassWindowID: request.PassWindowID, OrbitalStationID: request.OrbitalStationID, TaskCode: request.TaskCode, ExpiresAt: request.ExpiresAt}
	}
	var conjunction_jobs []domain.ConjunctionJob
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		for _, input := range inputs {
			placement, ok := tx.(interface {
				ValidatePassWindowOrbitalStation(context.Context, string, string) error
			})
			if !ok {
				return fmt.Errorf("task placement repository unavailable")
			}
			if err := placement.ValidatePassWindowOrbitalStation(ctx, input.PassWindowID, input.OrbitalStationID); err != nil {
				return err
			}
			task, err := tx.CreateConjunctionJob(ctx, input)
			if err != nil {
				return err
			}
			conjunction_jobs = append(conjunction_jobs, task)
		}
		return tx.WriteAudit(ctx, audit(meta, "task_orbital_window", requests[0].PassWindowID, "create_bulk", "success", nil))
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.BulkItemResult, len(conjunction_jobs))
	for i, task := range conjunction_jobs {
		result[i] = domain.BulkItemResult{Index: i, TaskCode: task.TaskCode, ConjunctionJobID: task.ID}
	}
	return result, nil
}

func (s *Service) ValidateBulkForOrbitalStation(requests []domain.ConjunctionJobRequest, orbital_stationID string) error {
	if err := domain.ValidateBulkRequests(requests, s.now()); err != nil {
		return err
	}
	for _, request := range requests {
		if request.OrbitalStationID != orbital_stationID {
			return fmt.Errorf("task orbital_station differs from orbital_window orbital_station: %w", domain.ErrConflict)
		}
	}
	return nil
}
