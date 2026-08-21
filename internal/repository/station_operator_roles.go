package repository

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
)

func (p *Postgres) ChangeStationOperatorRole(ctx context.Context, id string, role domain.StationOperatorRole) error {
	if err := (domain.StationOperator{ID: id, Name: "valid", Role: role}).Validate(); err != nil {
		return err
	}
	result, err := p.pool.Exec(ctx, `UPDATE station_operators SET role=$1 WHERE id=$2`, role, id)
	if err != nil {
		return fmt.Errorf("change station_operator role: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrNotFound
	}
	return nil
}

func (p *Postgres) StationOperatorsForRole(ctx context.Context, role domain.StationOperatorRole) ([]domain.StationOperator, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,name,role FROM station_operators WHERE role=$1 ORDER BY name`, role)
	if err != nil {
		return nil, fmt.Errorf("station_operators for role: %w", err)
	}
	defer rows.Close()
	items := make([]domain.StationOperator, 0)
	for rows.Next() {
		var item domain.StationOperator
		if err := rows.Scan(&item.ID, &item.Name, &item.Role); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
