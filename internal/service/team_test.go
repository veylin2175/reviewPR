package service

import (
	"context"
	"errors"
	"log/slog"
	"reviewPR/internal/service/mocks/service"
	"testing"

	"reviewPR/internal/domain/models"
	"reviewPR/internal/storage"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	TestTeamName    = "backend-devs"
	TestTeamID      = int64(1)
	BobID           = "bob_id"
	DavidID         = "david_id"
	BobInternalID   = 101
	DavidInternalID = 102
)

func TestHandleDeactivateTeamMembers_Success(t *testing.T) {
	mockRepo := mocks.NewRepositoryProvider(t)
	s := New(mockRepo, slog.Default())
	ctx := context.Background()

	mockRepo.On("GetTeamByName", ctx, TestTeamName).Return(&models.Team{
		ID:   TestTeamID,
		Name: TestTeamName,
	}, nil).Once()

	mockRepo.On("GetUserIDsByExternalIDs", ctx, TestTeamID, mock.AnythingOfType("[]string")).Return([]int{
		BobInternalID,
		DavidInternalID,
	}, nil).Once()

	mockRepo.On("DeactivateUsersInTeam", ctx, TestTeamID, mock.AnythingOfType("[]int")).Return(nil).Once()

	err := s.HandleDeactivateTeamMembers(ctx, TestTeamName, []string{BobID, DavidID})

	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestHandleDeactivateTeamMembers_ErrNoCandidate(t *testing.T) {
	mockRepo := mocks.NewRepositoryProvider(t)
	s := New(mockRepo, slog.Default())
	ctx := context.Background()

	mockRepo.On("GetTeamByName", ctx, TestTeamName).Return(&models.Team{
		ID:   TestTeamID,
		Name: TestTeamName,
	}, nil).Once()

	mockRepo.On("GetUserIDsByExternalIDs", ctx, TestTeamID, mock.AnythingOfType("[]string")).Return([]int{
		BobInternalID,
		DavidInternalID,
	}, nil).Once()

	mockRepo.On("DeactivateUsersInTeam", ctx, TestTeamID, mock.AnythingOfType("[]int")).Return(storage.ErrNoCandidate).Once()

	err := s.HandleDeactivateTeamMembers(ctx, TestTeamName, []string{BobID, DavidID})

	require.Error(t, err)
	require.True(t, errors.Is(err, storage.ErrCannotReassign), "Ошибка должна быть ErrCannotReassign")
	mockRepo.AssertExpectations(t)
}

func TestHandleDeactivateTeamMembers_TeamNotFound(t *testing.T) {
	mockRepo := mocks.NewRepositoryProvider(t)
	s := New(mockRepo, slog.Default())
	ctx := context.Background()

	mockRepo.On("GetTeamByName", ctx, TestTeamName).Return(nil, storage.ErrTeamNotFound).Once()

	err := s.HandleDeactivateTeamMembers(ctx, TestTeamName, []string{BobID})

	require.Error(t, err)
	require.True(t, errors.Is(err, storage.ErrTeamNotFound), "Ошибка должна быть ErrTeamNotFound")

	mockRepo.AssertNotCalled(t, "GetUserIDsByExternalIDs", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertNotCalled(t, "DeactivateUsersInTeam", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}
