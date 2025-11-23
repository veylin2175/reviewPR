package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reviewPR/internal/domain/models"
	"reviewPR/internal/storage"
)

// SaveTeam создает новую команду и возвращает внутренний ID.
func (s *Storage) SaveTeam(ctx context.Context, name string) (int64, error) {
	const op = "storage.postgres.SaveTeam"
	query := `
		INSERT INTO teams (name)
		VALUES ($1)
		RETURNING id
	`
	var teamID int64

	err := s.DB.QueryRowContext(ctx, query, name).Scan(&teamID)

	if err != nil {
		return 0, fmt.Errorf("%s: failed to save team: %w", op, err)
	}

	return teamID, nil
}

// GetTeamByName находит команду по team_name и возвращает внутренний ID и сам объект.
func (s *Storage) GetTeamByName(ctx context.Context, name string) (*models.Team, error) {
	const op = "storage.postgres.GetTeamByName"
	query := `
		SELECT id, name, created_at, updated_at
		FROM teams
		WHERE name = $1
	`
	team := &models.Team{}

	err := s.DB.QueryRowContext(ctx, query, name).Scan(
		&team.ID,
		&team.Name,
		&team.CreatedAt,
		&team.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, storage.ErrTeamNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return team, nil
}
