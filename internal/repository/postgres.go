package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"orbital-lidar-control/internal/db"
	"orbital-lidar-control/internal/domain"
)

type Postgres struct {
	pool *db.Pool
}

func NewPostgres(pool *db.Pool) *Postgres { return &Postgres{pool: pool} }

func (p *Postgres) InTx(ctx context.Context, fn func(Repository) error) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err := fn(&transaction{tx: tx}); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func (p *Postgres) Close() error { p.pool.Close(); return nil }

func (p *Postgres) CreatePassWindow(ctx context.Context, pass_window *domain.PassWindow) error {
	return createPassWindow(ctx, p.pool, pass_window)
}

func (p *Postgres) GetPassWindow(ctx context.Context, id string) (domain.PassWindow, error) {
	return getPassWindow(ctx, p.pool, id)
}

func (p *Postgres) AdvancePassWindow(ctx context.Context, id string, status domain.PassWindowStatus, version int64) error {
	return advancePassWindow(ctx, p.pool, id, status, version)
}

func (p *Postgres) CreateOrbitalStation(ctx context.Context, in OrbitalStationInput) (string, error) {
	return createOrbitalStation(ctx, p.pool, in)
}
func (p *Postgres) CreateConjunctionJob(ctx context.Context, in ConjunctionJobInput) (domain.ConjunctionJob, error) {
	return createConjunctionJob(ctx, p.pool, in)
}
func (p *Postgres) GetConjunctionJob(ctx context.Context, id string) (domain.ConjunctionJob, error) {
	return getConjunctionJob(ctx, p.pool, id)
}
func (p *Postgres) MoveConjunctionJob(ctx context.Context, id string, status domain.ConjunctionJobStatus, version int64, now time.Time) error {
	return moveConjunctionJob(ctx, p.pool, id, status, version, now)
}
func (p *Postgres) RecordActivation(ctx context.Context, in ActivationInput) error {
	return recordActivation(ctx, p.pool, in)
}
func (p *Postgres) CreateOrbitalWindow(ctx context.Context, in OrbitalWindowInput) (string, error) {
	return createOrbitalWindow(ctx, p.pool, in)
}
func (p *Postgres) AttachConjunctionJobs(ctx context.Context, orbital_windowID string, taskIDs []string) error {
	return attachConjunctionJobs(ctx, p.pool, orbital_windowID, taskIDs)
}
func (p *Postgres) CreateRangingReport(ctx context.Context, in RangingReportInput) (string, error) {
	return createRangingReport(ctx, p.pool, in)
}
func (p *Postgres) ReviewRangingReportRecord(ctx context.Context, id string, accepted bool, version int64, now time.Time) error {
	return reviewRangingReportRecord(ctx, p.pool, id, accepted, version, now)
}
func (p *Postgres) CreateConjunctionIncident(ctx context.Context, in ConjunctionIncidentInput) (string, error) {
	return createConjunctionIncident(ctx, p.pool, in)
}
func (p *Postgres) ListConjunctionJobs(ctx context.Context, offset, limit int, pass_windowID string, status domain.ConjunctionJobStatus) (Page, error) {
	return listConjunctionJobs(ctx, p.pool, offset, limit, pass_windowID, status)
}
func (p *Postgres) DueConjunctionIncidents(ctx context.Context, before time.Time, limit int) ([]ConjunctionIncidentInput, error) {
	return dueConjunctionIncidents(ctx, p.pool, before, limit)
}
func (p *Postgres) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, p.pool, in)
}

type transaction struct{ tx pgx.Tx }

func (t *transaction) InTx(_ context.Context, _ func(Repository) error) error {
	return errors.New("nested transaction")
}
func (t *transaction) Close() error { return nil }
func (t *transaction) CreatePassWindow(ctx context.Context, p *domain.PassWindow) error {
	return createPassWindow(ctx, t.tx, p)
}
func (t *transaction) GetPassWindow(ctx context.Context, id string) (domain.PassWindow, error) {
	return getPassWindow(ctx, t.tx, id)
}
func (t *transaction) AdvancePassWindow(ctx context.Context, id string, s domain.PassWindowStatus, v int64) error {
	return advancePassWindow(ctx, t.tx, id, s, v)
}
func (t *transaction) CreateOrbitalStation(ctx context.Context, in OrbitalStationInput) (string, error) {
	return createOrbitalStation(ctx, t.tx, in)
}
func (t *transaction) CreateConjunctionJob(ctx context.Context, in ConjunctionJobInput) (domain.ConjunctionJob, error) {
	return createConjunctionJob(ctx, t.tx, in)
}
func (t *transaction) GetConjunctionJob(ctx context.Context, id string) (domain.ConjunctionJob, error) {
	return getConjunctionJob(ctx, t.tx, id)
}
func (t *transaction) MoveConjunctionJob(ctx context.Context, id string, s domain.ConjunctionJobStatus, v int64, now time.Time) error {
	return moveConjunctionJob(ctx, t.tx, id, s, v, now)
}
func (t *transaction) RecordActivation(ctx context.Context, in ActivationInput) error {
	return recordActivation(ctx, t.tx, in)
}
func (t *transaction) CreateOrbitalWindow(ctx context.Context, in OrbitalWindowInput) (string, error) {
	return createOrbitalWindow(ctx, t.tx, in)
}
func (t *transaction) AttachConjunctionJobs(ctx context.Context, id string, ids []string) error {
	return attachConjunctionJobs(ctx, t.tx, id, ids)
}
func (t *transaction) CreateRangingReport(ctx context.Context, in RangingReportInput) (string, error) {
	return createRangingReport(ctx, t.tx, in)
}
func (t *transaction) ReviewRangingReportRecord(ctx context.Context, id string, accepted bool, v int64, now time.Time) error {
	return reviewRangingReportRecord(ctx, t.tx, id, accepted, v, now)
}
func (t *transaction) CreateConjunctionIncident(ctx context.Context, in ConjunctionIncidentInput) (string, error) {
	return createConjunctionIncident(ctx, t.tx, in)
}
func (t *transaction) ListConjunctionJobs(ctx context.Context, offset, limit int, pass_windowID string, status domain.ConjunctionJobStatus) (Page, error) {
	return listConjunctionJobs(ctx, t.tx, offset, limit, pass_windowID, status)
}
func (t *transaction) DueConjunctionIncidents(ctx context.Context, before time.Time, limit int) ([]ConjunctionIncidentInput, error) {
	return dueConjunctionIncidents(ctx, t.tx, before, limit)
}
func (t *transaction) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, t.tx, in)
}

type sqler interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func createPassWindow(ctx context.Context, q sqler, pass_window *domain.PassWindow) error {
	_, err := q.Exec(ctx, `INSERT INTO pass_windows(id,code,name,status,timezone,starts_at,ends_at,version,created_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, pass_window.ID, pass_window.Code, pass_window.Name, pass_window.Status, pass_window.Timezone, pass_window.StartsAt, pass_window.EndsAt, pass_window.Version, pass_window.CreatedBy)
	return wrapWrite(err)
}

func getPassWindow(ctx context.Context, q sqler, id string) (domain.PassWindow, error) {
	var p domain.PassWindow
	err := q.QueryRow(ctx, `SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM pass_windows WHERE id=$1`, id).Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Timezone, &p.StartsAt, &p.EndsAt, &p.Version, &p.CreatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.PassWindow{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.PassWindow{}, fmt.Errorf("get pass_window: %w", err)
	}
	return p, nil
}

func advancePassWindow(ctx context.Context, q sqler, id string, status domain.PassWindowStatus, version int64) error {
	result, err := q.Exec(ctx, `UPDATE pass_windows SET status=$1,version=version+1 WHERE id=$2 AND version=$3`, status, id, version)
	if err != nil {
		return fmt.Errorf("advance pass_window: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createOrbitalStation(ctx context.Context, q sqler, in OrbitalStationInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO orbital_stations(id,pass_window_id,code,airspace_lane,required_successes) VALUES ($1,$2,$3,$4,$5)`, id, in.PassWindowID, in.Code, in.AirspaceLane, in.RequiredSuccesses)
	return wrapID(err, id)
}

func createConjunctionJob(ctx context.Context, q sqler, in ConjunctionJobInput) (domain.ConjunctionJob, error) {
	s := domain.ConjunctionJob{ID: uuid.NewString(), PassWindowID: in.PassWindowID, OrbitalStationID: in.OrbitalStationID, TaskCode: in.TaskCode, Status: domain.ConjunctionJobQueued, ExpiresAt: in.ExpiresAt, Version: 1}
	_, err := q.Exec(ctx, `INSERT INTO conjunction_jobs(id,pass_window_id,orbital_station_id,task_code,status,expires_at,version) VALUES ($1,$2,$3,$4,$5,$6,$7)`, s.ID, s.PassWindowID, s.OrbitalStationID, s.TaskCode, s.Status, s.ExpiresAt, s.Version)
	return wrapConjunctionJob(err, s)
}

func getConjunctionJob(ctx context.Context, q sqler, id string) (domain.ConjunctionJob, error) {
	var s domain.ConjunctionJob
	err := q.QueryRow(ctx, `SELECT id,pass_window_id,orbital_station_id,task_code,status,completed_at,accepted_at,expires_at,version FROM conjunction_jobs WHERE id=$1`, id).Scan(&s.ID, &s.PassWindowID, &s.OrbitalStationID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ConjunctionJob{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.ConjunctionJob{}, fmt.Errorf("get task: %w", err)
	}
	return s, nil
}

func moveConjunctionJob(ctx context.Context, q sqler, id string, status domain.ConjunctionJobStatus, version int64, now time.Time) error {
	if status == domain.ConjunctionJobCompleted {
		result, err := q.Exec(ctx, `WITH eligible_orbital_station AS (
			SELECT id FROM orbital_stations WHERE id=(SELECT orbital_station_id FROM conjunction_jobs WHERE id=$3) AND completed_installs < required_successes FOR UPDATE
		), updated AS (
			UPDATE conjunction_jobs SET status=$1,version=version+1,completed_at=$2 WHERE id=$3 AND version=$4 AND EXISTS (SELECT 1 FROM eligible_orbital_station) RETURNING orbital_station_id
		)
		UPDATE orbital_stations SET completed_installs=completed_installs+1 WHERE id IN (SELECT orbital_station_id FROM updated)`, status, now, id, version)
		if err != nil {
			return fmt.Errorf("complete task: %w", err)
		}
		if result.RowsAffected() != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	result, err := q.Exec(ctx, `UPDATE conjunction_jobs SET status=$1,version=version+1,completed_at=CASE WHEN $1='completed' THEN $2 ELSE completed_at END,accepted_at=CASE WHEN $1='accepted' THEN $2 ELSE accepted_at END WHERE id=$3 AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("move task: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func recordActivation(ctx context.Context, q sqler, in ActivationInput) error {
	_, err := q.Exec(ctx, `INSERT INTO observation_events(id,conjunction_job_id,from_operator,to_operator,location,recorded_at,note) VALUES ($1,$2,$3,$4,$5,$6,$7)`, uuid.NewString(), in.ConjunctionJobID, in.From, in.To, in.Location, in.RecordedAt, in.Note)
	return wrapWrite(err)
}

func createOrbitalWindow(ctx context.Context, q sqler, in OrbitalWindowInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO orbital_windows(id,code,status,method,capacity) VALUES ($1,$2,'queued',$3,$4)`, id, in.Code, in.Method, in.Capacity)
	return wrapID(err, id)
}

func attachConjunctionJobs(ctx context.Context, q sqler, orbital_windowID string, taskIDs []string) error {
	for _, taskID := range taskIDs {
		if _, err := q.Exec(ctx, `INSERT INTO orbital_window_items(orbital_window_id,conjunction_job_id) VALUES ($1,$2)`, orbital_windowID, taskID); err != nil {
			return wrapWrite(err)
		}
		result, err := q.Exec(ctx, `UPDATE conjunction_jobs SET status='in_progress',version=version+1 WHERE id=$1 AND status='accepted' AND expires_at >= now()`, taskID)
		if err != nil {
			return wrapWrite(err)
		}
		if result.RowsAffected() != 1 {
			return fmt.Errorf("task %s is not eligible for orbital_station-round execution: %w", taskID, domain.ErrInvalidTransition)
		}
	}
	return nil
}

func createRangingReport(ctx context.Context, q sqler, in RangingReportInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO ranging_reports(id,conjunction_job_id,orbital_window_id,recorded_by,status,risk_score,scale,alert_threshold,observed_at) VALUES ($1,$2,$3,$4,'pending',$5,$6,$7,$8)`, id, in.ConjunctionJobID, in.OrbitalWindowID, in.RecorderID, in.RiskScore, in.Scale, in.AlertThreshold, in.ObservedAt)
	return wrapID(err, id)
}

func reviewRangingReportRecord(ctx context.Context, q sqler, id string, accepted bool, version int64, now time.Time) error {
	status := domain.RangingReportVerified
	if !accepted {
		status = domain.RangingReportRejected
	}
	result, err := q.Exec(ctx, `UPDATE ranging_reports SET status=$1,reviewed_at=$2,version=version+1 WHERE id=$3 AND status='pending' AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("review ranging_report: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createConjunctionIncident(ctx context.Context, q sqler, in ConjunctionIncidentInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO conjunction_incidents(id,conjunction_job_id,kind,status,reason,due_at) VALUES ($1,$2,$3,'open',$4,$5)`, id, in.ConjunctionJobID, in.Kind, in.Reason, in.DueAt)
	return wrapID(err, id)
}

func listConjunctionJobs(ctx context.Context, q sqler, offset, limit int, pass_windowID string, status domain.ConjunctionJobStatus) (Page, error) {
	page := Page{Offset: offset, Limit: limit, Items: make([]domain.ConjunctionJob, 0)}
	args := []any{limit, offset}
	where := "WHERE TRUE"
	if pass_windowID != "" {
		args = append(args, pass_windowID)
		where += fmt.Sprintf(" AND pass_window_id=$%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	query := fmt.Sprintf(`SELECT id,pass_window_id,orbital_station_id,task_code,status,completed_at,accepted_at,expires_at,version FROM conjunction_jobs %s ORDER BY created_at DESC LIMIT $1 OFFSET $2`, where)
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return Page{}, fmt.Errorf("list conjunction_jobs: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var s domain.ConjunctionJob
		if err := rows.Scan(&s.ID, &s.PassWindowID, &s.OrbitalStationID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version); err != nil {
			return Page{}, fmt.Errorf("scan task: %w", err)
		}
		page.Items = append(page.Items, s)
	}
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("list task rows: %w", err)
	}
	countWhere := "WHERE TRUE"
	countArgs := make([]any, 0, len(args)-2)
	if pass_windowID != "" {
		countArgs = append(countArgs, pass_windowID)
		countWhere += fmt.Sprintf(" AND pass_window_id=$%d", len(countArgs))
	}
	if status != "" {
		countArgs = append(countArgs, status)
		countWhere += fmt.Sprintf(" AND status=$%d", len(countArgs))
	}
	countQuery := fmt.Sprintf("SELECT count(*) FROM conjunction_jobs %s", countWhere)
	if err := q.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return Page{}, fmt.Errorf("count conjunction_jobs: %w", err)
	}
	return page, nil
}

func dueConjunctionIncidents(ctx context.Context, q sqler, before time.Time, limit int) ([]ConjunctionIncidentInput, error) {
	rows, err := q.Query(ctx, `SELECT conjunction_job_id,kind,reason,due_at FROM conjunction_incidents WHERE status IN ('open','in_progress') AND due_at <= $1 ORDER BY due_at LIMIT $2`, before, limit)
	if err != nil {
		return nil, fmt.Errorf("due conjunction_incidents: %w", err)
	}
	defer rows.Close()
	out := make([]ConjunctionIncidentInput, 0)
	for rows.Next() {
		var item ConjunctionIncidentInput
		if err := rows.Scan(&item.ConjunctionJobID, &item.Kind, &item.Reason, &item.DueAt); err != nil {
			return nil, fmt.Errorf("scan safety_alert: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func writeAudit(ctx context.Context, q sqler, in AuditInput) error {
	detail := in.Detail
	if len(detail) == 0 {
		detail = []byte(`{}`)
	}
	if !json.Valid(detail) {
		return fmt.Errorf("invalid audit detail: %w", domain.ErrConflict)
	}
	_, err := q.Exec(ctx, `INSERT INTO audit_events(id,request_id,station_operator_id,object_type,object_id,action,outcome,detail) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, uuid.NewString(), in.RequestID, in.StationOperatorID, in.ObjectType, in.ObjectID, in.Action, in.Outcome, detail)
	return wrapWrite(err)
}

func wrapWrite(err error) error {
	if err == nil {
		return nil
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "22003", "22P02", "23502", "23503", "23505", "23514":
			return fmt.Errorf("repository write: %w: %w", err, domain.ErrConflict)
		}
	}
	return fmt.Errorf("repository write: %w", err)
}
func wrapID(err error, id string) (string, error) {
	if err != nil {
		return "", wrapWrite(err)
	}
	return id, nil
}
func wrapConjunctionJob(err error, s domain.ConjunctionJob) (domain.ConjunctionJob, error) {
	if err != nil {
		return domain.ConjunctionJob{}, wrapWrite(err)
	}
	return s, nil
}
