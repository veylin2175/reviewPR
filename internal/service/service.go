package service

import (
	"context"
	"log/slog"
	"reviewPR/internal/domain/models"
	"reviewPR/internal/storage/postgres"
)

// RepositoryProvider объединяет все репозитории
type RepositoryProvider interface {
	User
	Team
	PullRequest
	postgres.StatsStorage
}

// User определяет методы для работы с пользователями
type User interface {
	UpsertUser(ctx context.Context, externalID string, name string, teamID int64, isActive bool) (*models.User, error)
	GetUserByExternalID(ctx context.Context, externalID string) (*models.User, error)
	GetUserByInternalID(ctx context.Context, internalID int64) (*models.User, error)
	UpdateUserStatus(ctx context.Context, externalID string, isActive bool) error
	GetActiveTeamMembers(ctx context.Context, teamID int64, excludeInternalIDs []int64) ([]models.User, error)
	GetUserIDsByExternalIDs(ctx context.Context, teamID int64, externalIDs []string) ([]int, error)
	DeactivateUsersInTeam(ctx context.Context, teamID int64, userIDs []int) error
}

// Team определяет методы для работы с командами
type Team interface {
	SaveTeam(ctx context.Context, name string) (int64, error)
	GetTeamByName(ctx context.Context, name string) (*models.Team, error)
}

// PullRequest определяет методы для работы с PR
type PullRequest interface {
	CreatePR(ctx context.Context, pr *models.PullRequest, reviewerInternalIDs []int64) error
	MarkPRMerged(ctx context.Context, prExternalID string) (*models.PullRequest, error)
	ReplaceReviewer(ctx context.Context, prExternalID string, oldReviewerInternalID int64, newReviewerInternalID int64) error
	GetReviewingPRs(ctx context.Context, reviewerExternalID string) ([]models.PullRequest, error)
	GetPRByExternalID(ctx context.Context, prExternalID string) (*models.PullRequest, error)
}

// Service содержит все репозитории (хранилища) и предоставляет методы для работы с бизнес-логикой приложения
type Service struct {
	repo RepositoryProvider
	log  *slog.Logger
}

// New создает новый Service Layer
func New(repo RepositoryProvider, log *slog.Logger) *Service {
	return &Service{
		repo: repo,
		log:  log,
	}
}

// APIService определяет интерфейс для всех методов бизнес-логики, используемых HTTP-обработчиками
type APIService interface {
	HandleCreateTeam(ctx context.Context, name string) (int64, error)
	HandleAddTeamMember(ctx context.Context, teamName string, externalID string, name string) (*models.User, error)

	HandleCreatePR(ctx context.Context, authorExternalID string, prTitle string, prExternalID string, teamName string) (*models.PullRequest, error)
	HandleMarkPRMerged(ctx context.Context, prExternalID string) (*models.PullRequest, error)
	HandleReplaceReviewer(ctx context.Context, prExternalID string, oldReviewerExternalID string) (*models.PullRequest, error)
	HandleGetReviewingPRs(ctx context.Context, reviewerExternalID string) ([]models.PullRequest, error)
}
