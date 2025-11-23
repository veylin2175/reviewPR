package handlers

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"log/slog"
	"net/http"
	"reviewPR/internal/lib/http/api"
	"reviewPR/internal/lib/http/mapping"
	"reviewPR/internal/lib/logger/sl"
)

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
		status, apiErr := mapping.MapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	log.Info("team member added", slog.Int64("team_member_id", user.ID))

	api.RespondJSON(w, http.StatusOK, user)
}
