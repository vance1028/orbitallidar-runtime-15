package repository

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
)

func (p *Postgres) PassWindowProgress(ctx context.Context, pass_windowID string) (domain.PassWindowProgress, error) {
	return pass_windowProgress(ctx, p.pool, pass_windowID)
}

func pass_windowProgress(ctx context.Context, q sqler, pass_windowID string) (domain.PassWindowProgress, error) {
	var progress domain.PassWindowProgress
	progress.PassWindowID = pass_windowID
	err := q.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM orbital_stations WHERE pass_window_id=$1),
		COALESCE((SELECT sum(required_successes) FROM orbital_stations WHERE pass_window_id=$1),0),
		count(*) FILTER (WHERE status='completed'),
		count(*) FILTER (WHERE status='accepted'),
		count(*) FILTER (WHERE status='in_progress'),
		count(*) FILTER (WHERE status='verified'),
		count(*) FILTER (WHERE status='rejected'),
		count(*) FILTER (WHERE status='archived')
		FROM conjunction_jobs WHERE pass_window_id=$1`, pass_windowID).Scan(&progress.OrbitalStations, &progress.Required, &progress.Completed, &progress.Accepted, &progress.InProgress, &progress.Verified, &progress.Rejected, &progress.Archived)
	if err != nil {
		return domain.PassWindowProgress{}, fmt.Errorf("pass_window progress: %w", err)
	}
	return progress, nil
}
