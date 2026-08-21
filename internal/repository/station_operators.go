package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"orbital-lidar-control/internal/domain"
)

func (p *Postgres) CreateStationOperator(ctx context.Context, station_operator domain.StationOperator) error {
	return createStationOperator(ctx, p.pool, station_operator)
}
func (t *transaction) CreateStationOperator(ctx context.Context, station_operator domain.StationOperator) error {
	return createStationOperator(ctx, t.tx, station_operator)
}

func (p *Postgres) GetStationOperator(ctx context.Context, id string) (domain.StationOperator, error) {
	return getStationOperator(ctx, p.pool, id)
}
func (t *transaction) GetStationOperator(ctx context.Context, id string) (domain.StationOperator, error) {
	return getStationOperator(ctx, t.tx, id)
}

func createStationOperator(ctx context.Context, q sqler, station_operator domain.StationOperator) error {
	if err := station_operator.Validate(); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `INSERT INTO station_operators(id,name,role) VALUES ($1,$2,$3)`, station_operator.ID, station_operator.Name, station_operator.Role)
	return wrapWrite(err)
}

func getStationOperator(ctx context.Context, q sqler, id string) (domain.StationOperator, error) {
	var station_operator domain.StationOperator
	err := q.QueryRow(ctx, `SELECT id,name,role FROM station_operators WHERE id=$1`, id).Scan(&station_operator.ID, &station_operator.Name, &station_operator.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.StationOperator{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.StationOperator{}, fmt.Errorf("get station_operator: %w", err)
	}
	return station_operator, nil
}
