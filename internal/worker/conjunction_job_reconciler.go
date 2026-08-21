package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"orbital-lidar-control/internal/domain"
)

type ConjunctionJobExpiryRepository interface {
	ExpiringConjunctionJobs(context.Context, time.Time, int) ([]domain.ConjunctionJob, error)
}

type ConjunctionJobExpiryReconciler struct {
	repo    ConjunctionJobExpiryRepository
	log     *slog.Logger
	metrics *Metrics
}

func NewConjunctionJobExpiryReconciler(repo ConjunctionJobExpiryRepository, logger *slog.Logger, metrics *Metrics) *ConjunctionJobExpiryReconciler {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &ConjunctionJobExpiryReconciler{repo: repo, log: logger, metrics: metrics}
}

func (r *ConjunctionJobExpiryReconciler) Reconcile(ctx context.Context, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.repo == nil {
		return fmt.Errorf("task expiry repository is nil")
	}
	r.metrics.RecordRun()
	items, err := r.repo.ExpiringConjunctionJobs(ctx, now, 100)
	if err != nil {
		r.metrics.RecordFailure()
		return err
	}
	r.metrics.RecordDue(len(items))
	for _, item := range items {
		r.log.Warn("task is near expiry", "conjunction_job_id", item.ID, "task_code", item.TaskCode, "expires_at", item.ExpiresAt)
	}
	return nil
}
