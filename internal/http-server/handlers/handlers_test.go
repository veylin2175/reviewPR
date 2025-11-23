package handlers

import (
	"bytes"
	"encoding/json"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reviewPR/internal/domain/models"
	mocks "reviewPR/internal/http-server/handlers/mocks/handlers"
	"reviewPR/internal/storage"
	"testing"
)

func setupHandler(t *testing.T) (*Handler, *mocks.ServiceProvider) {
	mockService := mocks.NewServiceProvider(t)
	h := NewHandler(mockService, slog.Default())
	return h, mockService
}

func TestDeactivateTeamMembers_Success(t *testing.T) {
	h, mockService := setupHandler(t)

	teamName := "backend-devs"
	userIDs := []string{"user1", "user2"}
	reqBody, _ := json.Marshal(DeactivateMembersRequest{
		TeamName:        teamName,
		UserExternalIDs: userIDs,
	})

	mockService.On("HandleDeactivateTeamMembers",
		mock.Anything,
		teamName,
		userIDs,
	).Return(nil).Once()

	req := httptest.NewRequest(http.MethodPost, "/deactivate", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.DeactivateTeamMembers(rr, req)

	require.Equal(t, http.StatusOK, rr.Code, "Ожидался статус 200 OK")
	require.Contains(t, rr.Body.String(), "Users successfully deactivated")
	mockService.AssertExpectations(t)
}

func TestDeactivateTeamMembers_ErrCannotReassign(t *testing.T) {
	h, mockService := setupHandler(t)

	teamName := "backend-devs"
	userIDs := []string{"user1", "user2"}
	reqBody, _ := json.Marshal(DeactivateMembersRequest{TeamName: teamName, UserExternalIDs: userIDs})

	mockService.On("HandleDeactivateTeamMembers",
		mock.Anything,
		teamName,
		userIDs,
	).Return(storage.ErrCannotReassign).Once()

	req := httptest.NewRequest(http.MethodPost, "/deactivate", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.DeactivateTeamMembers(rr, req)

	require.Equal(t, http.StatusUnprocessableEntity, rr.Code, "Ожидался статус 422 Unprocessable Entity")

	var errResponse APIError
	err := json.Unmarshal(rr.Body.Bytes(), &errResponse)

	require.NoError(t, err, "Тело ответа должно быть валидным JSON")

	mockService.AssertExpectations(t)
}

func TestDeactivateTeamMembers_InvalidJSON(t *testing.T) {
	h, mockService := setupHandler(t)

	reqBody := `{"team_name": "backend-devs", "user_external_ids": ["user1"`

	req := httptest.NewRequest(http.MethodPost, "/deactivate", bytes.NewReader([]byte(reqBody)))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.DeactivateTeamMembers(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code, "Ожидался статус 400 Bad Request")

	mockService.AssertNotCalled(t, "HandleDeactivateTeamMembers", mock.Anything, mock.Anything, mock.Anything)
}

func TestCreatePR_Success(t *testing.T) {
	h, mockService := setupHandler(t)

	prResult := &models.PullRequest{
		ExternalID:        "pr-123",
		AssignedReviewers: []string{"charlie_id", "alice_id"},
	}

	reqBody := `{"author_external_id": "bob_id", "pr_title": "Feature", "pr_external_id": "pr-123", "team_name": "backend-devs"}`

	mockService.On("HandleCreatePR",
		mock.Anything,
		"bob_id",
		"Feature",
		"pr-123",
		"backend-devs",
	).Return(prResult, nil).Once()

	req := httptest.NewRequest(http.MethodPost, "/create", bytes.NewReader([]byte(reqBody)))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.CreatePR(rr, req)

	require.Equal(t, http.StatusCreated, rr.Code, "Ожидался статус 201 Created")

	require.Contains(t, rr.Body.String(), `"pull_request_id":"pr-123"`, "Тело ответа должно содержать ключ pull_request_id с правильным значением.")

	mockService.AssertExpectations(t)
}
