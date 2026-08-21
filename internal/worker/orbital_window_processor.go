package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type OrbitalWindowJob struct {
	ID          string
	Attempts    int
	MaxAttempts int
}
type OrbitalWindowExecutor interface {
	Execute(context.Context, OrbitalWindowJob) error
}

type OrbitalWindowProcessor struct {
	executor OrbitalWindowExecutor
	policy   RetryPolicy
	logger   *slog.Logger
	metrics  *Metrics
}

func NewOrbitalWindowProcessor(executor OrbitalWindowExecutor, policy RetryPolicy, logger *slog.Logger, metrics *Metrics) *OrbitalWindowProcessor {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &OrbitalWindowProcessor{executor: executor, policy: policy, logger: logger, metrics: metrics}
}

func (p *OrbitalWindowProcessor) Process(ctx context.Context, job OrbitalWindowJob) error {
	if job.ID == "" {
		return fmt.Errorf("orbital_window job id is required")
	}
	if p.executor == nil {
		return fmt.Errorf("orbital_window executor is nil")
	}
	policy := p.policy
	if job.MaxAttempts > 0 && policy.Attempts > job.MaxAttempts {
		policy.Attempts = job.MaxAttempts
	}
	start := time.Now()
	err := RunWithRetry(ctx, policy, func(callCtx context.Context) error { job.Attempts++; return p.executor.Execute(callCtx, job) })
	p.metrics.RecordRun()
	if err != nil {
		p.metrics.RecordFailure()
		p.logger.Error("orbital_window job failed", "orbital_window_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start), "error", err)
		return err
	}
	p.logger.Info("orbital_window job completed", "orbital_window_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start))
	return nil
}
