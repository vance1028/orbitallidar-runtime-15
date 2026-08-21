package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"orbital-lidar-control/internal/repository"
)

type cancellationRepository struct {
	repository.Repository
}

func (cancellationRepository) DueConjunctionIncidents(ctx context.Context, _ time.Time, _ int) ([]repository.ConjunctionIncidentInput, error) {
	return nil, ctx.Err()
}

func (cancellationRepository) DueConjunctionIncidentsDetached(context.Context, time.Time, int) ([]repository.ConjunctionIncidentInput, error) {
	return nil, nil
}

func TestDueConjunctionIncidentQueryPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := New(cancellationRepository{}).DueConjunctionIncidents(ctx, time.Now().UTC(), 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v", err)
	}
}
