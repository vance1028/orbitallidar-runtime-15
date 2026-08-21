package repository

import (
	"context"
	"fmt"
	"time"

	"orbital-lidar-control/internal/domain"
)

type ConjunctionJobCounts struct {
	Queued     int
	Completed  int
	Transit    int
	Accepted   int
	InProgress int
	Verified   int
	Rejected   int
	Archived   int
}

func (p *Postgres) ConjunctionJobCounts(ctx context.Context, pass_windowID string) (ConjunctionJobCounts, error) {
	var counts ConjunctionJobCounts
	err := p.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='queued'),count(*) FILTER (WHERE status='completed'),count(*) FILTER (WHERE status='activation_pending'),count(*) FILTER (WHERE status='accepted'),count(*) FILTER (WHERE status='in_progress'),count(*) FILTER (WHERE status='verified'),count(*) FILTER (WHERE status='rejected'),count(*) FILTER (WHERE status='archived') FROM conjunction_jobs WHERE pass_window_id=$1`, pass_windowID).Scan(&counts.Queued, &counts.Completed, &counts.Transit, &counts.Accepted, &counts.InProgress, &counts.Verified, &counts.Rejected, &counts.Archived)
	if err != nil {
		return ConjunctionJobCounts{}, fmt.Errorf("task counts: %w", err)
	}
	return counts, nil
}

func (p *Postgres) ExpiringConjunctionJobs(ctx context.Context, before time.Time, limit int) ([]domain.ConjunctionJob, error) {
	return p.expiringConjunctionJobs(ctx, "", before, limit)
}

func (p *Postgres) ExpiringConjunctionJobsForPassWindow(ctx context.Context, pass_windowID string, before time.Time, limit int) ([]domain.ConjunctionJob, error) {
	return p.expiringConjunctionJobs(ctx, pass_windowID, before, limit)
}

func (p *Postgres) expiringConjunctionJobs(ctx context.Context, pass_windowID string, before time.Time, limit int) ([]domain.ConjunctionJob, error) {
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	query := `SELECT id,pass_window_id,orbital_station_id,task_code,status,completed_at,accepted_at,expires_at,version FROM conjunction_jobs WHERE status NOT IN ('verified','archived') AND expires_at <= $1`
	args := []any{before, limit}
	if pass_windowID != "" {
		query += " AND pass_window_id=$3"
		args = append(args, pass_windowID)
	}
	query += " ORDER BY expires_at LIMIT $2"
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("expiring conjunction_jobs: %w", err)
	}
	defer rows.Close()
	items := make([]domain.ConjunctionJob, 0)
	for rows.Next() {
		var task domain.ConjunctionJob
		if err := rows.Scan(&task.ID, &task.PassWindowID, &task.OrbitalStationID, &task.TaskCode, &task.Status, &task.CompletedAt, &task.AcceptedAt, &task.ExpiresAt, &task.Version); err != nil {
			return nil, fmt.Errorf("scan expiring task: %w", err)
		}
		items = append(items, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read expiring conjunction_jobs: %w", err)
	}
	return items, nil
}
