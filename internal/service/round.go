package service

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
)

func (s *Service) StartOrbitalWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeOrbitalWindow(ctx, meta, id, version, domain.OrbitalWindowRunning, "start")
}

func (s *Service) CompleteOrbitalWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeOrbitalWindow(ctx, meta, id, version, domain.OrbitalWindowCompleted, "complete")
}

func (s *Service) CancelOrbitalWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeOrbitalWindow(ctx, meta, id, version, domain.OrbitalWindowCancelled, "cancel")
}

func (s *Service) changeOrbitalWindow(ctx context.Context, meta RequestMeta, id string, version int64, next domain.OrbitalWindowStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			StartOrbitalWindow(context.Context, string, int64) error
			CompleteOrbitalWindow(context.Context, string, int64) error
			CancelOrbitalWindow(context.Context, string, int64) error
		})
		if !ok {
			return fmt.Errorf("orbital_window repository unavailable")
		}
		var err error
		switch next {
		case domain.OrbitalWindowRunning:
			err = repo.StartOrbitalWindow(ctx, id, version)
		case domain.OrbitalWindowCompleted:
			err = repo.CompleteOrbitalWindow(ctx, id, version)
		case domain.OrbitalWindowCancelled:
			err = repo.CancelOrbitalWindow(ctx, id, version)
		}
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "orbital_window", id, action, "success", nil))
	})
}
