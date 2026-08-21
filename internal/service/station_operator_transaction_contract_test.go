package service

import (
	"context"
	"errors"
	"testing"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/repository"
)

type station_operatorTransactionRepository struct {
	repository.Repository
	station_operators map[string]domain.StationOperator
	auditErr          error
}

func (r *station_operatorTransactionRepository) InTx(ctx context.Context, fn func(repository.Repository) error) error {
	pending := make(map[string]domain.StationOperator, len(r.station_operators))
	for id, station_operator := range r.station_operators {
		pending[id] = station_operator
	}
	tx := &station_operatorTransactionRepository{station_operators: pending, auditErr: r.auditErr}
	if err := fn(tx); err != nil {
		return err
	}
	r.station_operators = pending
	return nil
}

func (r *station_operatorTransactionRepository) CreateStationOperatorOutsideTransaction(_ context.Context, station_operator domain.StationOperator) error {
	r.station_operators[station_operator.ID] = station_operator
	return nil
}

func (r *station_operatorTransactionRepository) CreateStationOperator(_ context.Context, station_operator domain.StationOperator) error {
	r.station_operators[station_operator.ID] = station_operator
	return nil
}

func (r *station_operatorTransactionRepository) WriteAudit(context.Context, repository.AuditInput) error {
	return r.auditErr
}

func TestStationOperatorRegistrationRollsBackWhenAuditFails(t *testing.T) {
	repo := &station_operatorTransactionRepository{station_operators: map[string]domain.StationOperator{}, auditErr: errors.New("audit rejected")}
	_, err := New(repo).RegisterStationOperator(t.Context(), RequestMeta{RequestID: "station_operator-create"}, "Rollback StationOperator", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("station_operator registration succeeded despite audit failure")
	}
	if len(repo.station_operators) != 0 {
		t.Fatalf("persisted station_operators=%d", len(repo.station_operators))
	}
}
