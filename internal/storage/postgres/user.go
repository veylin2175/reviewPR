package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/lib/pq"
	"reviewPR/internal/domain/models"
	"reviewPR/internal/storage"
)

// UpsertUser создает или обновляет пользователя.
func (s *Storage) UpsertUser(ctx context.Context, externalID string, name string, teamID int64, isActive bool) (*models.User, error) {
	const op = "storage.postgres.UpsertUser"

	query := `
		INSERT INTO users (external_user_id, name, team_id, is_active)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (external_user_id) DO UPDATE 
		SET 
			name = EXCLUDED.name,
			team_id = EXCLUDED.team_id,
			is_active = EXCLUDED.is_active,
			updated_at = NOW()
		RETURNING id, external_user_id, name, team_id, is_active, created_at, updated_at
	`
	user := &models.User{}

	err := s.DB.QueryRowContext(ctx, query, externalID, name, teamID, isActive).Scan(
		&user.ID,
		&user.ExternalID,
		&user.Name,
		&user.TeamID,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

// GetUserByExternalID находит пользователя по его внешнему ID.
func (s *Storage) GetUserByExternalID(ctx context.Context, externalID string) (*models.User, error) {
	const op = "storage.postgres.GetUserByExternalID"
	query := `
		SELECT id, external_user_id, name, team_id, is_active, created_at, updated_at
		FROM users
		WHERE external_user_id = $1
	`
	user := &models.User{}

	err := s.DB.QueryRowContext(ctx, query, externalID).Scan(
		&user.ID,
		&user.ExternalID,
		&user.Name,
		&user.TeamID,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, storage.ErrUserNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

// UpdateUserStatus обновляет флаг is_active пользователя.
func (s *Storage) UpdateUserStatus(ctx context.Context, externalID string, isActive bool) error {
	const op = "storage.postgres.UpdateUserStatus"
	query := `
		UPDATE users 
		SET is_active = $2, updated_at = NOW()
		WHERE external_user_id = $1
	`
	res, err := s.DB.ExecContext(ctx, query, externalID, isActive)
	if err != nil {
		return fmt.Errorf("%s: failed to execute update: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: failed to get rows affected: %w", op, err)
	}

	if rowsAffected == 0 {
		return storage.ErrUserNotFound
	}

	return nil
}

// GetActiveTeamMembers возвращает всех активных пользователей из команды,
// исключая тех, чьи внутренние ID находятся в excludeInternalIDs.
func (s *Storage) GetActiveTeamMembers(ctx context.Context, teamID int64, excludeInternalIDs []int64) ([]models.User, error) {
	const op = "storage.postgres.GetActiveTeamMembers"

	query := `
		SELECT id, external_user_id, name, team_id, is_active, created_at, updated_at
		FROM users
		WHERE team_id = $1 AND is_active = TRUE 
		  AND id != ANY($2)
	`

	rows, err := s.DB.QueryContext(ctx, query, teamID, pq.Array(excludeInternalIDs))
	if err != nil {
		return nil, fmt.Errorf("%s: query failed: %w", op, err)
	}
	defer rows.Close()

	var members []models.User
	for rows.Next() {
		var user models.User
		if err = rows.Scan(
			&user.ID,
			&user.ExternalID,
			&user.Name,
			&user.TeamID,
			&user.IsActive,
			&user.CreatedAt,
			&user.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("%s: row scan failed: %w", op, err)
		}
		members = append(members, user)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("%s: rows error: %w", op, rows.Err())
	}

	return members, nil
}

// GetUserByInternalID находит пользователя по его внутреннему ID.
func (s *Storage) GetUserByInternalID(ctx context.Context, internalID int64) (*models.User, error) {
	const op = "storage.postgres.GetUserByInternalID"
	query := `
		SELECT id, external_user_id, name, team_id, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	user := &models.User{}

	err := s.DB.QueryRowContext(ctx, query, internalID).Scan(
		&user.ID,
		&user.ExternalID,
		&user.Name,
		&user.TeamID,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, storage.ErrUserNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

// DeactivateUsersInTeam обновляет статус is_active на FALSE для списка пользователей в команде.
func (s *Storage) DeactivateUsersInTeam(ctx context.Context, teamID int64, userIDs []int) error {
	const op = "storage.DeactivateUsersInTeam"

	query := `
        UPDATE users 
        SET is_active = FALSE 
        WHERE team_id = $1 AND id = ANY($2)`

	_, err := s.DB.ExecContext(ctx, query, teamID, pq.Array(userIDs))
	if err != nil {
		return fmt.Errorf("%s: update failed: %w", op, err)
	}
	return nil
}

// GetUserIDsByExternalIDs находит внутренние ID (PK) для списка внешних ID.
func (s *Storage) GetUserIDsByExternalIDs(ctx context.Context, teamID int64, externalIDs []string) ([]int, error) {
	const op = "storage.GetUserIDsByExternalIDs"

	query := `
        SELECT id FROM users 
        WHERE team_id = $1 AND external_user_id = ANY($2)`

	rows, err := s.DB.QueryContext(ctx, query, teamID, pq.Array(externalIDs))
	if err != nil {
		return nil, fmt.Errorf("%s: query failed: %w", op, err)
	}

	var userIDs []int
	for rows.Next() {
		var id int
		if err = rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("%s: scan failed: %w", op, err)
		}
		userIDs = append(userIDs, id)
	}

	if len(userIDs) != len(externalIDs) {
		return nil, storage.ErrUserNotFound
	}

	return userIDs, nil
}
