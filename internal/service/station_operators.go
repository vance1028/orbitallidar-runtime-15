package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
)

func (s *Service) RegisterStationOperator(ctx context.Context, meta RequestMeta, name string, role domain.StationOperatorRole) (domain.StationOperator, error) {
	station_operator := domain.StationOperator{ID: uuid.NewString(), Name: name, Role: role}
	if err := station_operator.Validate(); err != nil {
		return domain.StationOperator{}, err
	}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			CreateStationOperator(context.Context, domain.StationOperator) error
		})
		if !ok {
			return fmt.Errorf("station_operator repository unavailable")
		}
		if err := repo.CreateStationOperator(ctx, station_operator); err != nil {
			return fmt.Errorf("register station_operator: %w", err)
		}
		return tx.WriteAudit(ctx, audit(meta, "station_operator", station_operator.ID, "create", "success", nil))
	})
	if err != nil {
		return domain.StationOperator{}, err
	}
	return station_operator, nil
}

func (s *Service) LoadStationOperator(ctx context.Context, id string) (domain.StationOperator, error) {
	if repo, ok := s.repo.(interface {
		GetStationOperator(context.Context, string) (domain.StationOperator, error)
	}); ok {
		return repo.GetStationOperator(ctx, id)
	}
	return domain.StationOperator{}, fmt.Errorf("station_operator repository unavailable")
}

var _ repository.Repository = (*repository.Postgres)(nil)
