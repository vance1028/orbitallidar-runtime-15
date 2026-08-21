package service

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
)

func (s *Service) ListPassWindows(ctx context.Context, filter repository.PassWindowFilter) ([]domain.PassWindow, int, error) {
	repo, ok := s.repo.(interface {
		ListPassWindows(context.Context, repository.PassWindowFilter) ([]domain.PassWindow, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("pass_window query repository unavailable")
	}
	items, total, err := repo.ListPassWindows(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.PassWindow(nil), items...), total, nil
}

func (s *Service) ListPassWindowOrbitalStations(ctx context.Context, pass_windowID string) ([]domain.OrbitalStation, error) {
	repo, ok := s.repo.(interface {
		ListPassWindowOrbitalStations(context.Context, string) ([]domain.OrbitalStation, error)
	})
	if !ok {
		return nil, fmt.Errorf("orbital_station query repository unavailable")
	}
	items, err := repo.ListPassWindowOrbitalStations(ctx, pass_windowID)
	if err != nil {
		return nil, err
	}
	return append([]domain.OrbitalStation(nil), items...), nil
}
