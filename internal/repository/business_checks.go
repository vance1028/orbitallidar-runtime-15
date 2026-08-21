package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"orbital-lidar-control/internal/domain"
)

func (p *Postgres) ValidatePassWindowOrbitalStation(ctx context.Context, pass_windowID, orbital_stationID string) error {
	return validatePassWindowOrbitalStation(ctx, p.pool, pass_windowID, orbital_stationID)
}

func (t *transaction) ValidatePassWindowOrbitalStation(ctx context.Context, pass_windowID, orbital_stationID string) error {
	return validatePassWindowOrbitalStation(ctx, t.tx, pass_windowID, orbital_stationID)
}

func validatePassWindowOrbitalStation(ctx context.Context, q sqler, pass_windowID, orbital_stationID string) error {
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM orbital_stations WHERE id=$1 AND pass_window_id=$2)`, orbital_stationID, pass_windowID).Scan(&exists); err != nil {
		return fmt.Errorf("validate pass_window orbital_station: %w", err)
	}
	if !exists {
		return fmt.Errorf("orbital_station does not belong to pass_window: %w", domain.ErrConflict)
	}
	return nil
}

func (p *Postgres) ValidateRangingReportTarget(ctx context.Context, taskID, orbital_windowID string) error {
	return validateRangingReportTarget(ctx, p.pool, taskID, orbital_windowID)
}

func (t *transaction) ValidateRangingReportTarget(ctx context.Context, taskID, orbital_windowID string) error {
	return validateRangingReportTarget(ctx, t.tx, taskID, orbital_windowID)
}

func validateRangingReportTarget(ctx context.Context, q sqler, taskID, orbital_windowID string) error {
	var taskStatus, orbital_windowStatus string
	err := q.QueryRow(ctx, `SELECT s.status,b.status FROM orbital_window_items bs JOIN conjunction_jobs s ON s.id=bs.conjunction_job_id JOIN orbital_windows b ON b.id=bs.orbital_window_id WHERE bs.conjunction_job_id=$1 AND bs.orbital_window_id=$2`, taskID, orbital_windowID).Scan(&taskStatus, &orbital_windowStatus)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("task is not attached to orbital_window: %w", domain.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("validate ranging_report target: %w", err)
	}
	if taskStatus != string(domain.ConjunctionJobInProgress) || orbital_windowStatus != string(domain.OrbitalWindowRunning) {
		return fmt.Errorf("task and orbital_station round are not ready for an ranging_report: %w", domain.ErrInvalidTransition)
	}
	return nil
}

func (p *Postgres) RangingReportTaskID(ctx context.Context, ranging_reportID string) (string, error) {
	return ranging_reportConjunctionJobID(ctx, p.pool, ranging_reportID)
}

func (t *transaction) RangingReportTaskID(ctx context.Context, ranging_reportID string) (string, error) {
	return ranging_reportConjunctionJobID(ctx, t.tx, ranging_reportID)
}

func ranging_reportConjunctionJobID(ctx context.Context, q sqler, ranging_reportID string) (string, error) {
	var taskID string
	if err := q.QueryRow(ctx, `SELECT conjunction_job_id FROM ranging_reports WHERE id=$1`, ranging_reportID).Scan(&taskID); err == pgx.ErrNoRows {
		return "", domain.ErrNotFound
	} else if err != nil {
		return "", fmt.Errorf("get ranging_report task: %w", err)
	}
	return taskID, nil
}
