package repository

import (
	"context"
	"fmt"

	"orbital-lidar-control/internal/domain"
)

func (p *Postgres) CreateConjunctionJobsBulk(ctx context.Context, inputs []ConjunctionJobInput) ([]domain.ConjunctionJob, error) {
	var conjunction_jobs []domain.ConjunctionJob
	err := p.InTx(ctx, func(tx Repository) error {
		for _, input := range inputs {
			task, err := tx.CreateConjunctionJob(ctx, input)
			if err != nil {
				return fmt.Errorf("create task %s: %w", input.TaskCode, err)
			}
			conjunction_jobs = append(conjunction_jobs, task)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return append([]domain.ConjunctionJob(nil), conjunction_jobs...), nil
}

func ValidateBulkCapacity(inputs []ConjunctionJobInput, capacity int) error {
	if capacity < 1 || len(inputs) > capacity {
		return domain.ErrCapacityExceeded
	}
	return nil
}
