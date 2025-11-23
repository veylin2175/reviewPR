package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reviewPR/internal/domain/models"
	"reviewPR/internal/lib/logger/sl"
	"reviewPR/internal/storage"
)

// HandleCreateTeam реализует бизнес-логику создания новой команды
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

// HandleAddTeamMember обрабатывает запрос на добавление/обновление члена команды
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

// HandleDeactivateTeamMembers деактивирует пользователей и переназначает их открытые PR.
func (s *Service) HandleDeactivateTeamMembers(ctx context.Context, teamName string, userExternalIDs []string) error {
	const op = "service.HandleDeactivateTeamMembers"

	team, err := s.repo.GetTeamByName(ctx, teamName)
	if err != nil {
		s.log.Error("team not found", slog.String("op", op), slog.String("team_name", teamName), sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	userIDs, err := s.repo.GetUserIDsByExternalIDs(ctx, team.ID, userExternalIDs)
	if err != nil {
		s.log.Error("failed to get user IDs", slog.String("op", op), sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	err = s.repo.DeactivateUsersInTeam(ctx, team.ID, userIDs)

	if errors.Is(err, storage.ErrNoCandidate) {
		s.log.Warn("cannot safely reassign PRs due to no active candidates", slog.String("op", op))
		return storage.ErrCannotReassign
	}

	if err != nil {
		s.log.Error("deactivation transaction failed", slog.String("op", op), sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	s.log.Info("users successfully deactivated and PRs reassigned", slog.String("op", op))
	return nil
}
