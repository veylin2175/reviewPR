package handlers

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"log/slog"
	"net/http"
	"reviewPR/internal/lib/http/api"
	"reviewPR/internal/lib/logger/sl"
	"reviewPR/internal/storage"
)

// CreateTeamRequest DTO для создания команды
type CreateTeamRequest struct {
	Name string `json:"team_name"`
}

// DeactivateMembersRequest DTO для массовой деактивации пользователей.
type DeactivateMembersRequest struct {
	TeamName        string   `json:"team_name" validate:"required"`
	UserExternalIDs []string `json:"user_external_ids" validate:"required,min=1"`
}

// CreateTeam handles POST /api/v1/teams
func (h *Handler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.team.CreateTeam"

	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", chi.RouteContext(r.Context()).RoutePattern()),
	)

	var req CreateTeamRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Error("failed to decode request body", sl.Err(err))
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("invalid JSON body"))
		return
	}

	if req.Name == "" {
		log.Error("missing team name")
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("team_name is required"))
		return
	}

	teamID, err := h.service.HandleCreateTeam(r.Context(), req.Name)

	if err != nil {
		log.Error("failed to handle CreateTeam in service layer", sl.Err(err))
		status, apiErr := mapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	log.Info("team created", slog.Int64("team_id", teamID))

	api.RespondJSON(w, http.StatusCreated, map[string]int64{"team_id": teamID})
}

// AddTeamMemberRequest DTO для добавления/обновления члена команды
type AddTeamMemberRequest struct {
	TeamName   string `json:"team_name"`
	ExternalID string `json:"external_user_id"`
	Name       string `json:"user_name"`
}

// AddTeamMember handles POST /api/v1/team/add
func (h *Handler) AddTeamMember(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.team.AddTeamMember"

	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", chi.RouteContext(r.Context()).RoutePattern()),
	)

	var req AddTeamMemberRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Error("failed to decode request body", sl.Err(err))
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("invalid JSON body"))
		return
	}

	if req.TeamName == "" || req.ExternalID == "" || req.Name == "" {
		log.Error("missing required fields")
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("missing required fields"))
		return
	}

	user, err := h.service.HandleAddTeamMember(r.Context(), req.TeamName, req.ExternalID, req.Name)

	if err != nil {
		log.Error("failed to handle AddTeamMember in service layer", sl.Err(err))
		status, apiErr := mapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	log.Info("team member added", slog.Int64("team_member_id", user.ID))

	api.RespondJSON(w, http.StatusOK, user)
}

// DeactivateTeamMembers handles POST /api/v1/team/deactivate
func (h *Handler) DeactivateTeamMembers(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.team.DeactivateTeamMembers"
	log := h.log.With(slog.String("op", op))

	var req DeactivateMembersRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Error("failed to decode request", sl.Err(err))
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("invalid JSON body"))
		return
	}

	err := h.service.HandleDeactivateTeamMembers(r.Context(), req.TeamName, req.UserExternalIDs)

	if err != nil {
		log.Error("service failed to deactivate members or reassign PRs", sl.Err(err))

		status, apiErr := mapDeactivationServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	log.Info("users deactivated and PRs reassigned successfully", slog.Any("users", req.UserExternalIDs))
	api.RespondJSON(w, http.StatusOK, map[string]string{
		"message": "Users successfully deactivated and open PRs reassigned to new reviewers.",
	})
}

func mapDeactivationServiceError(err error) (int, *api.ErrorAPI) {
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
