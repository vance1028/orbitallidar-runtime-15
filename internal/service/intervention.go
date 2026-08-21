package service

import (
	"context"
	"fmt"
	"time"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
)

func (s *Service) OpenConjunctionIncident(ctx context.Context, meta RequestMeta, in repository.ConjunctionIncidentInput) (string, error) {
	if in.DueAt.IsZero() {
		in.DueAt = s.now().Add(72 * time.Hour)
	}
	safety_alert := domain.ConjunctionIncident{ConjunctionJobID: in.ConjunctionJobID, Kind: in.Kind, Status: domain.ConjunctionIncidentOpen, Reason: in.Reason, DueAt: in.DueAt}
	if err := safety_alert.Validate(s.now()); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		var err error
		id, err = tx.CreateConjunctionIncident(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "safety_alert", id, "open", "success", nil))
	})
	return id, err
}

func (s *Service) CloseConjunctionIncident(ctx context.Context, meta RequestMeta, id string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			CloseConjunctionIncident(context.Context, string, time.Time) error
		})
		if !ok {
			return fmt.Errorf("safety_alert repository unavailable")
		}
		if err := repo.CloseConjunctionIncident(ctx, id, s.now()); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "safety_alert", id, "close", "success", nil))
	})
}

func (s *Service) MarkConjunctionIncidentInProgress(ctx context.Context, meta RequestMeta, id string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			MarkConjunctionIncidentInProgress(context.Context, string) error
		})
		if !ok {
			return fmt.Errorf("safety_alert repository unavailable")
		}
		if err := repo.MarkConjunctionIncidentInProgress(ctx, id); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "safety_alert", id, "start", "success", nil))
	})
}
