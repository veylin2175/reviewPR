package service

import (
	"context"
	"fmt"
	"log/slog"
	"reviewPR/internal/lib/logger/sl"
	"reviewPR/internal/storage/postgres"
)

// HandleGetAssignmentStats возвращает статистику назначений по ревьюерам.
func (s *Service) HandleGetAssignmentStats(ctx context.Context) ([]postgres.ReviewerStats, error) {
	const op = "service.HandleGetAssignmentStats"

	stats, err := s.repo.GetReviewerAssignmentStats(ctx)
	if err != nil {
		s.log.Error("failed to get assignment stats", slog.String("op", op), sl.Err(err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return stats, nil
}
