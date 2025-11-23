package mapping

import (
	"errors"
	"net/http"
	"reviewPR/internal/lib/http/api"
	"reviewPR/internal/storage"
)

// MapServiceError функция для преобразования внутренних ошибок в HTTP-статусы
func MapServiceError(err error) (int, *api.ErrorAPI) {
	if errors.Is(err, storage.ErrTeamNotFound) || errors.Is(err, storage.ErrUserNotFound) || errors.Is(err, storage.ErrPRNotFound) {
		return http.StatusNotFound, api.NewNotFoundError(err.Error())
	}
	if errors.Is(err, storage.ErrPRExists) || errors.Is(err, storage.ErrTeamExists) {
		return http.StatusConflict, api.NewConflictError(err.Error())
	}
	if errors.Is(err, storage.ErrNoCandidate) {
		return http.StatusUnprocessableEntity, api.NewBusinessRuleError(err.Error())
	}

	if errors.Is(err, storage.ErrNotAssigned) {
		return http.StatusUnprocessableEntity, api.NewClientError("Reviewer is not currently assigned to this PR.")
	}

	return http.StatusInternalServerError, api.NewInternalError("internal server error")
}

func MapDeactivationServiceError(err error) (int, *api.ErrorAPI) {
	if errors.Is(err, storage.ErrTeamNotFound) {
		return http.StatusNotFound, api.NewNotFoundError("team not found")
	}
	if errors.Is(err, storage.ErrUserNotFound) {
		return http.StatusNotFound, api.NewNotFoundError("one or more users not found or not in team")
	}
	if errors.Is(err, storage.ErrCannotReassign) {
		return http.StatusUnprocessableEntity, api.NewClientError("Cannot safely reassign PRs. No active candidates available in the team.")
	}

	return http.StatusInternalServerError, api.NewInternalError("Failed to perform user deactivation and reassignment.")
}
