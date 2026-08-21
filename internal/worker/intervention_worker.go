package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"orbital-lidar-control/internal/service"
)

type ConjunctionIncidentWorker struct {
	service  *service.Service
	interval time.Duration
	log      *slog.Logger
}

func NewConjunctionIncidentWorker(svc *service.Service, interval time.Duration, logger *slog.Logger) *ConjunctionIncidentWorker {
	if interval <= 0 {
		interval = time.Minute
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &ConjunctionIncidentWorker{service: svc, interval: interval, log: logger}
}

func (w *ConjunctionIncidentWorker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if w.service == nil {
			return fmt.Errorf("safety_alert service is nil")
		}
		if err := w.reconcile(ctx); err != nil && ctx.Err() == nil {
			w.log.Error("safety_alert reconciliation failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (w *ConjunctionIncidentWorker) reconcile(ctx context.Context) error {
	items, err := w.service.DueConjunctionIncidents(ctx, time.Now().UTC(), 100)
	if err != nil {
		return err
	}
	for _, item := range items {
		w.log.Warn("safety_alert is due", "conjunction_job_id", item.ConjunctionJobID, "kind", item.Kind, "due_at", item.DueAt)
	}
	return nil
}
