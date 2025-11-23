package postgres

import (
	"context"
	"fmt"
)

// ReviewerStats DTO для статистики назначений по ревьюеру
type ReviewerStats struct {
	ReviewerExternalID string
	AssignedCount      int
}

// StatsStorage определяет метод для получения статистики
type StatsStorage interface {
	GetReviewerAssignmentStats(ctx context.Context) ([]ReviewerStats, error)
}

// GetReviewerAssignmentStats получает статистику
func (s *Storage) GetReviewerAssignmentStats(ctx context.Context) ([]ReviewerStats, error) {
	const op = "storage.GetReviewerAssignmentStats"

	query := `
        SELECT 
            u.external_user_id,
            COUNT(*) AS assigned_count
        FROM pr_reviewers pr
        JOIN users u ON pr.reviewer_id = u.id
        GROUP BY u.external_user_id
        ORDER BY assigned_count DESC`

	rows, err := s.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: query failed: %w", op, err)
	}
	defer rows.Close()

	var stats []ReviewerStats
	for rows.Next() {
		var stat ReviewerStats
		if err = rows.Scan(&stat.ReviewerExternalID, &stat.AssignedCount); err != nil {
			return nil, fmt.Errorf("%s: scan failed: %w", op, err)
		}
		stats = append(stats, stat)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iteration error: %w", op, err)
	}

	return stats, nil
}
