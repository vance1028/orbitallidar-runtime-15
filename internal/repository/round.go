package repository

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
)

func (p *Postgres) StartOrbitalWindow(ctx context.Context, id string, version int64) error {
	return changeOrbitalWindow(ctx, p.pool, id, domain.OrbitalWindowRunning, version)
}
func (p *Postgres) CompleteOrbitalWindow(ctx context.Context, id string, version int64) error {
	return changeOrbitalWindow(ctx, p.pool, id, domain.OrbitalWindowCompleted, version)
}
func (p *Postgres) CancelOrbitalWindow(ctx context.Context, id string, version int64) error {
	return changeOrbitalWindow(ctx, p.pool, id, domain.OrbitalWindowCancelled, version)
}
func (t *transaction) StartOrbitalWindow(ctx context.Context, id string, version int64) error {
	return changeOrbitalWindow(ctx, t.tx, id, domain.OrbitalWindowRunning, version)
}
func (t *transaction) CompleteOrbitalWindow(ctx context.Context, id string, version int64) error {
	return changeOrbitalWindow(ctx, t.tx, id, domain.OrbitalWindowCompleted, version)
}
func (t *transaction) CancelOrbitalWindow(ctx context.Context, id string, version int64) error {
	return changeOrbitalWindow(ctx, t.tx, id, domain.OrbitalWindowCancelled, version)
}

func changeOrbitalWindow(ctx context.Context, q sqler, id string, status domain.OrbitalWindowStatus, version int64) error {
	if status == domain.OrbitalWindowCancelled {
		var changed int
		err := q.QueryRow(ctx, `WITH changed AS (
			UPDATE orbital_windows SET status='cancelled',version=version+1,completed_at=now()
			WHERE id=$1 AND version=$2 AND status IN ('queued','running')
			AND NOT EXISTS (SELECT 1 FROM ranging_reports WHERE orbital_window_id=$1)
			RETURNING id
		), restored AS (
			UPDATE conjunction_jobs s SET status='accepted',version=version+1
			FROM orbital_window_items bs, changed
			WHERE bs.orbital_window_id=changed.id AND s.id=bs.conjunction_job_id AND s.status='in_progress'
			RETURNING s.id
		)
		SELECT count(*) FROM changed`, id, version).Scan(&changed)
		if err != nil {
			return fmt.Errorf("cancel orbital_window: %w", err)
		}
		if changed != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	allowedFrom := []string{}
	switch status {
	case domain.OrbitalWindowRunning:
		allowedFrom = []string{string(domain.OrbitalWindowQueued)}
	case domain.OrbitalWindowCompleted:
		allowedFrom = []string{string(domain.OrbitalWindowRunning)}
	default:
		return domain.ErrInvalidTransition
	}
	result, err := q.Exec(ctx, `UPDATE orbital_windows SET status=$1,version=version+1,started_at=CASE WHEN $1='running' THEN now() ELSE started_at END,completed_at=CASE WHEN $1='completed' THEN now() ELSE completed_at END
		WHERE id=$2 AND version=$3 AND status=ANY($4)
		AND ($1 <> 'completed' OR NOT EXISTS (
			SELECT 1 FROM orbital_window_items bs
			LEFT JOIN ranging_reports r ON r.orbital_window_id=bs.orbital_window_id AND r.conjunction_job_id=bs.conjunction_job_id
			WHERE bs.orbital_window_id=$2 AND (r.id IS NULL OR r.status='pending')
		))`, status, id, version, allowedFrom)
	if err != nil {
		return fmt.Errorf("change orbital_window: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
