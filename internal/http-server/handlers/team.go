package handlers

import (
	"encoding/json"
	"net/http"
	"reviewPR/internal/lib/http/api"
)

// CreateTeamRequest DTO для создания команды
type CreateTeamRequest struct {
	Name string `json:"team_name"`
}

// CreateTeam handles POST /api/v1/teams
func (h *Handler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	var req CreateTeamRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("invalid JSON body"))
		return
	}

	if req.Name == "" {
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("team_name is required"))
		return
	}

	teamID, err := h.service.HandleCreateTeam(r.Context(), req.Name)

	if err != nil {
		status, apiErr := mapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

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
	var req AddTeamMemberRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("invalid JSON body"))
		return
	}

	if req.TeamName == "" || req.ExternalID == "" || req.Name == "" {
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("missing required fields"))
		return
	}

	user, err := h.service.HandleAddTeamMember(r.Context(), req.TeamName, req.ExternalID, req.Name)

	if err != nil {
		status, apiErr := mapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	api.RespondJSON(w, http.StatusOK, user)
}
