package service

import (
	"context"

	"orbital-lidar-control/internal/domain"
	"orbital-lidar-control/internal/pagination"
)

func (s *Service) SearchConjunctionJobs(ctx context.Context, query pagination.Query, pass_windowID string, status domain.ConjunctionJobStatus) (pagination.Page[domain.ConjunctionJob], error) {
	query = pagination.Normalize(query.Offset, query.Limit)
	page, err := s.repo.ListConjunctionJobs(ctx, query.Offset, query.Limit, pass_windowID, status)
	if err != nil {
		return pagination.Page[domain.ConjunctionJob]{}, err
	}
	return pagination.From(page.Items, page.Total, query), nil
}
