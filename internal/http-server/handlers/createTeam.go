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

// CreateTeamRequest DTO для создания команды
type CreateTeamRequest struct {
	Name string `json:"team_name"`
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
		status, apiErr := mapping.MapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	log.Info("team created", slog.Int64("team_id", teamID))

	api.RespondJSON(w, http.StatusCreated, map[string]int64{"team_id": teamID})
}
