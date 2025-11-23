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

// MergePRRequest DTO для слияния PR
type MergePRRequest struct {
	ExternalPRID string `json:"pull_request_id"`
}

// MergePR handles POST /api/v1/pr/merge
func (h *Handler) MergePR(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.pr.MergePR"

	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", chi.RouteContext(r.Context()).RoutePattern()),
	)

	var req MergePRRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Error("failed to decode request body", sl.Err(err))
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("invalid JSON body"))
		return
	}

	if req.ExternalPRID == "" {
		log.Error("pull_request_id is required")
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("pull_request_id is required"))
		return
	}

	pr, err := h.service.HandleMarkPRMerged(r.Context(), req.ExternalPRID)

	if err != nil {
		log.Error("failed to handle MarkPRMerged in service layer", sl.Err(err))
		status, apiErr := mapping.MapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	log.Info("pr merged", slog.Int64("pr_id", pr.ID))

	api.RespondJSON(w, http.StatusOK, pr)
}
