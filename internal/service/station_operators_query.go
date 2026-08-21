package service

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
)

func (s *Service) ListStationOperators(ctx context.Context, role domain.StationOperatorRole, limit, offset int) ([]domain.StationOperator, int, error) {
	repo, ok := s.repo.(interface {
		ListStationOperators(context.Context, domain.StationOperatorRole, int, int) ([]domain.StationOperator, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("station_operator query repository unavailable")
	}
	items, total, err := repo.ListStationOperators(ctx, role, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.StationOperator(nil), items...), total, nil
}

func (s *Service) RenameStationOperator(ctx context.Context, meta RequestMeta, id, name string) error {
	if err := validateCode(name, "station_operator name"); err != nil {
		return err
	}
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			RenameStationOperator(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("station_operator mutation repository unavailable")
		}
		if err := repo.RenameStationOperator(ctx, id, name); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "station_operator", id, "rename", "success", nil))
	})
}
