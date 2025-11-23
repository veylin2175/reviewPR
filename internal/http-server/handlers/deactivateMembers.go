package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"reviewPR/internal/lib/http/api"
	"reviewPR/internal/lib/http/mapping"
	"reviewPR/internal/lib/logger/sl"
)

// DeactivateMembersRequest DTO для массовой деактивации пользователей.
type DeactivateMembersRequest struct {
	TeamName        string   `json:"team_name" validate:"required"`
	UserExternalIDs []string `json:"user_external_ids" validate:"required,min=1"`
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

		status, apiErr := mapping.MapDeactivationServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	log.Info("users deactivated and PRs reassigned successfully", slog.Any("users", req.UserExternalIDs))
	api.RespondJSON(w, http.StatusOK, map[string]string{
		"message": "Users successfully deactivated and open PRs reassigned to new reviewers.",
	})
}
