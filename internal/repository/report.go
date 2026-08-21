package repository

import (
	"context"
	"fmt"
	"time"

	"orbital-lidar-control/internal/domain"
)

func (p *Postgres) OpenConjunctionIncidentCount(ctx context.Context, pass_windowID string) (int, error) {
	var count int
	if err := p.pool.QueryRow(ctx, `SELECT count(*) FROM conjunction_incidents d JOIN conjunction_jobs s ON s.id=d.conjunction_job_id WHERE s.pass_window_id=$1 AND d.status IN ('open','in_progress')`, pass_windowID).Scan(&count); err != nil {
		return 0, fmt.Errorf("open safety_alert count: %w", err)
	}
	return count, nil
}

func (p *Postgres) ComplianceReport(ctx context.Context, pass_windowID string, now time.Time) (domain.ComplianceReport, error) {
	progress, err := p.PassWindowProgress(ctx, pass_windowID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	expiring, err := p.ExpiringConjunctionJobsForPassWindow(ctx, pass_windowID, now.Add(48*time.Hour), 100)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	count, err := p.OpenConjunctionIncidentCount(ctx, pass_windowID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	return domain.ComplianceReport{PassWindowID: pass_windowID, GeneratedAt: now.UTC(), Progress: progress, Expiring: expiring, OpenConjunctionIncidents: count}, nil
}
