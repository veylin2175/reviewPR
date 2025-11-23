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

// ReplaceReviewerRequest DTO для замены ревьювера
type ReplaceReviewerRequest struct {
	ExternalPRID  string `json:"pull_request_id"`
	OldReviewerID string `json:"old_reviewer_id"`
}

// ReplaceReviewer handles POST /api/v1/pr/replace
func (h *Handler) ReplaceReviewer(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.pr.ReplaceReviewer"

	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", chi.RouteContext(r.Context()).RoutePattern()),
	)

	var req ReplaceReviewerRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Error("failed to decode request body", sl.Err(err))
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("invalid JSON body"))
		return
	}

	if req.ExternalPRID == "" || req.OldReviewerID == "" {
		log.Error("missing required fields")
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("missing pull_request_id or old_reviewer_id"))
		return
	}

	pr, err := h.service.HandleReplaceReviewer(r.Context(), req.ExternalPRID, req.OldReviewerID)

	if err != nil {
		log.Error("failed to handle ReplaceReviewer in service layer", sl.Err(err))
		status, apiErr := mapping.MapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	log.Info("reviewer replaced")

	api.RespondJSON(w, http.StatusOK, pr)
}
