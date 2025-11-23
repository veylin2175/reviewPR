package handlers

import (
	"github.com/go-chi/chi/v5"
	"log/slog"
	"net/http"
	"reviewPR/internal/lib/http/api"
	"reviewPR/internal/lib/http/mapping"
	"reviewPR/internal/lib/logger/sl"
)

// GetReviewingPRs handles GET /api/v1/user/getReview?reviewer_id={external_id}
func (h *Handler) GetReviewingPRs(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.pr.GetReviewingPRs"

	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", chi.RouteContext(r.Context()).RoutePattern()),
	)

	reviewerExternalID := r.URL.Query().Get("reviewer_id")

	if reviewerExternalID == "" {
		log.Error("reviewer_id is required")
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("query parameter 'reviewer_id' is required"))
		return
	}

	prs, err := h.service.HandleGetReviewingPRs(r.Context(), reviewerExternalID)

	if err != nil {
		log.Error("failed to handle GetReviewingPRs in service layer", sl.Err(err))
		status, apiErr := mapping.MapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	api.RespondJSON(w, http.StatusOK, prs)
}
