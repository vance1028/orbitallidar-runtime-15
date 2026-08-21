package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"orbital-lidar-control/internal/domain"
)

func (p *Postgres) CloseConjunctionIncident(ctx context.Context, id string, now time.Time) error {
	return closeConjunctionIncident(ctx, p.pool, id, now)
}
func (t *transaction) CloseConjunctionIncident(ctx context.Context, id string, now time.Time) error {
	return closeConjunctionIncident(ctx, t.tx, id, now)
}

func (p *Postgres) GetConjunctionIncident(ctx context.Context, id string) (domain.ConjunctionIncident, error) {
	var d domain.ConjunctionIncident
	err := p.pool.QueryRow(ctx, `SELECT id,conjunction_job_id,kind,status,reason,due_at,closed_at FROM conjunction_incidents WHERE id=$1`, id).Scan(&d.ID, &d.ConjunctionJobID, &d.Kind, &d.Status, &d.Reason, &d.DueAt, &d.ClosedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ConjunctionIncident{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.ConjunctionIncident{}, fmt.Errorf("get safety_alert: %w", err)
	}
	return d, nil
}

func closeConjunctionIncident(ctx context.Context, q sqler, id string, now time.Time) error {
	result, err := q.Exec(ctx, `UPDATE conjunction_incidents SET status='closed',closed_at=$1 WHERE id=$2 AND status IN ('open','in_progress')`, now, id)
	if err != nil {
		return fmt.Errorf("close safety_alert: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (p *Postgres) MarkConjunctionIncidentInProgress(ctx context.Context, id string) error {
	return markConjunctionIncidentInProgress(ctx, p.pool, id)
}

func (t *transaction) MarkConjunctionIncidentInProgress(ctx context.Context, id string) error {
	return markConjunctionIncidentInProgress(ctx, t.tx, id)
}

func markConjunctionIncidentInProgress(ctx context.Context, q sqler, id string) error {
	result, err := q.Exec(ctx, `UPDATE conjunction_incidents SET status='in_progress' WHERE id=$1 AND status='open'`, id)
	if err != nil {
		return fmt.Errorf("mark safety_alert in progress: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
