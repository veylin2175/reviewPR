package handlers

import (
	"github.com/go-chi/chi/v5"
	"log/slog"
	"net/http"
	"reviewPR/internal/lib/http/api"
	"reviewPR/internal/lib/logger/sl"
)

// GetAssignmentStats handles GET /api/v1/stats/assignments
func (h *Handler) GetAssignmentStats(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.pr.GetAssignmentStats"

	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", chi.RouteContext(r.Context()).RoutePattern()),
	)

	stats, err := h.service.HandleGetAssignmentStats(r.Context())

	if err != nil {
		log.Error("failed to get assignment stats from service", sl.Err(err))
		api.RespondError(w, http.StatusInternalServerError, api.NewInternalError("could not retrieve statistics"))
		return
	}

	log.Info("assignment stats retrieved successfully")
	api.RespondJSON(w, http.StatusOK, stats)
}
