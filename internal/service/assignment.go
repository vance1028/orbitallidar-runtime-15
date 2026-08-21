package service

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
)

func (s *Service) AssignOrbitalStation(ctx context.Context, meta RequestMeta, assignment domain.Assignment, station_operator domain.StationOperator) error {
	if err := domain.CanAssign(station_operator, assignment); err != nil {
		return err
	}
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			CreateAssignment(context.Context, domain.Assignment) error
			ValidatePassWindowOrbitalStation(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("assignment repository unavailable")
		}
		if err := repo.ValidatePassWindowOrbitalStation(ctx, assignment.PassWindowID, assignment.OrbitalStationID); err != nil {
			return err
		}
		if err := repo.CreateAssignment(ctx, assignment); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "assignment", assignment.ID, "create", "success", nil))
	})
}

func (s *Service) AdvanceAssignment(ctx context.Context, meta RequestMeta, id, next string, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			AdvanceAssignment(context.Context, string, string, int64) error
		})
		if !ok {
			return fmt.Errorf("assignment repository unavailable")
		}
		if err := repo.AdvanceAssignment(ctx, id, next, version); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "assignment", id, next, "success", nil))
	})
}
