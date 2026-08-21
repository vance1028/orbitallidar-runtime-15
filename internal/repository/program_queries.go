package repository

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
)

type PassWindowFilter struct {
	Status domain.PassWindowStatus
	Search string
	Limit  int
	Offset int
}

func (p *Postgres) ListPassWindows(ctx context.Context, filter PassWindowFilter) ([]domain.PassWindow, int, error) {
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 50
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	where := "WHERE TRUE"
	args := []any{filter.Limit, filter.Offset}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		where += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", len(args), len(args))
	}
	rows, err := p.pool.Query(ctx, fmt.Sprintf(`SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM pass_windows %s ORDER BY starts_at DESC LIMIT $1 OFFSET $2`, where), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list cases: %w", err)
	}
	defer rows.Close()
	items := make([]domain.PassWindow, 0)
	for rows.Next() {
		var item domain.PassWindow
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Status, &item.Timezone, &item.StartsAt, &item.EndsAt, &item.Version, &item.CreatedBy); err != nil {
			return nil, 0, fmt.Errorf("scan pass_window: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	countArgs := args[2:]
	countWhere := "WHERE TRUE"
	if filter.Status != "" {
		countWhere += " AND status=$1"
	}
	if filter.Search != "" {
		index := 1
		if filter.Status != "" {
			index = 2
		}
		countWhere += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", index, index)
	}
	var total int
	if err := p.pool.QueryRow(ctx, "SELECT count(*) FROM pass_windows "+countWhere, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count cases: %w", err)
	}
	return items, total, nil
}

func (p *Postgres) ListPassWindowOrbitalStations(ctx context.Context, pass_windowID string) ([]domain.OrbitalStation, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,pass_window_id,code,airspace_lane,required_successes,completed_installs FROM orbital_stations WHERE pass_window_id=$1 ORDER BY code`, pass_windowID)
	if err != nil {
		return nil, fmt.Errorf("list pass_window orbital_stations: %w", err)
	}
	defer rows.Close()
	items := make([]domain.OrbitalStation, 0)
	for rows.Next() {
		var item domain.OrbitalStation
		if err := rows.Scan(&item.ID, &item.PassWindowID, &item.Code, &item.AirspaceLane, &item.RequiredSuccesses, &item.Completed); err != nil {
			return nil, fmt.Errorf("scan orbital_station: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
