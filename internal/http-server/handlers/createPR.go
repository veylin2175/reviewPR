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

// CreatePRRequest DTO для создания PR
type CreatePRRequest struct {
	AuthorID     string `json:"author_external_id"`
	Title        string `json:"pr_title"`
	ExternalPRID string `json:"pr_external_id"`
	TeamName     string `json:"team_name"`
}

// CreatePR handles POST /pr/create
func (h *Handler) CreatePR(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.pr.CreatePR"

	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", chi.RouteContext(r.Context()).RoutePattern()),
	)

	var req CreatePRRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Error("failed to decode request body", sl.Err(err))
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("invalid JSON body"))
		return
	}

	if req.AuthorID == "" || req.Title == "" || req.ExternalPRID == "" || req.TeamName == "" {
		log.Error("missing required fields")
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("missing required fields"))
		return
	}

	log.Info("request body decoded", slog.Any("request", req))

	pr, err := h.service.HandleCreatePR(r.Context(), req.AuthorID, req.Title, req.ExternalPRID, req.TeamName)

	if err != nil {
		log.Error("failed to handle CreatePR in service layer", sl.Err(err))
		status, apiErr := mapping.MapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	log.Info("pr created", slog.Int64("pr_id", pr.ID))

	api.RespondJSON(w, http.StatusCreated, pr)
}
