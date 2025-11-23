package service

import (
	"context"
	"errors"
	"fmt"
	"reviewPR/internal/domain/models"
	"reviewPR/internal/storage"
)

// HandleCreateTeam реализует бизнес-логику создания новой команды.
func (s *Service) HandleCreateTeam(ctx context.Context, name string) (int64, error) {
	const op = "service.HandleCreateTeam"

	_, err := s.repo.GetTeamByName(ctx, name)
	if err == nil {
		return 0, storage.ErrTeamExists
	}
	if !errors.Is(err, storage.ErrTeamNotFound) {
		return 0, fmt.Errorf("%s: check existing team failed: %w", op, err)
	}

	teamID, err := s.repo.SaveTeam(ctx, name)
	if err != nil {
		return 0, fmt.Errorf("%s: save team failed: %w", op, err)
	}

	return teamID, nil
}

// HandleAddTeamMember обрабатывает запрос на добавление/обновление члена команды.
// Эта операция является UPSERT в рамках логики приложения.
func (s *Service) HandleAddTeamMember(ctx context.Context, teamName string, externalID string, name string) (*models.User, error) {
	const op = "service.HandleAddTeamMember"
	const isActive = true

	team, err := s.repo.GetTeamByName(ctx, teamName)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.UpsertUser(ctx, externalID, name, team.ID, isActive)
	if err != nil {
		return nil, fmt.Errorf("%s: upsert user failed: %w", op, err)
	}

	return user, nil
}
