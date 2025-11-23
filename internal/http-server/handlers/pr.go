package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"reviewPR/internal/lib/http/api"
	"reviewPR/internal/storage"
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
	var req CreatePRRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("invalid JSON body"))
		return
	}

	if req.AuthorID == "" || req.Title == "" || req.ExternalPRID == "" || req.TeamName == "" {
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("missing required fields"))
		return
	}

	pr, err := h.service.HandleCreatePR(r.Context(), req.AuthorID, req.Title, req.ExternalPRID, req.TeamName)

	if err != nil {
		status, apiErr := mapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	api.RespondJSON(w, http.StatusCreated, pr)
}

// MergePRRequest DTO для слияния PR
type MergePRRequest struct {
	ExternalPRID string `json:"pull_request_id"`
}

// MergePR handles POST /api/v1/pr/merge
func (h *Handler) MergePR(w http.ResponseWriter, r *http.Request) {
	var req MergePRRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("invalid JSON body"))
		return
	}

	if req.ExternalPRID == "" {
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("pull_request_id is required"))
		return
	}

	pr, err := h.service.HandleMarkPRMerged(r.Context(), req.ExternalPRID)

	if err != nil {
		status, apiErr := mapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	api.RespondJSON(w, http.StatusOK, pr)
}

// ReplaceReviewerRequest DTO для замены ревьювера
type ReplaceReviewerRequest struct {
	ExternalPRID  string `json:"pull_request_id"`
	OldReviewerID string `json:"old_reviewer_id"`
}

// ReplaceReviewer handles POST /api/v1/pr/replace
func (h *Handler) ReplaceReviewer(w http.ResponseWriter, r *http.Request) {
	var req ReplaceReviewerRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("invalid JSON body"))
		return
	}

	if req.ExternalPRID == "" || req.OldReviewerID == "" {
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("missing pull_request_id or old_reviewer_id"))
		return
	}

	pr, err := h.service.HandleReplaceReviewer(r.Context(), req.ExternalPRID, req.OldReviewerID)

	if err != nil {
		status, apiErr := mapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	api.RespondJSON(w, http.StatusOK, pr)
}

// GetReviewingPRs handles GET /api/v1/user/getReview?reviewer_id={external_id}
func (h *Handler) GetReviewingPRs(w http.ResponseWriter, r *http.Request) {
	reviewerExternalID := r.URL.Query().Get("reviewer_id")

	if reviewerExternalID == "" {
		api.RespondError(w, http.StatusBadRequest, api.NewClientError("query parameter 'reviewer_id' is required"))
		return
	}

	prs, err := h.service.HandleGetReviewingPRs(r.Context(), reviewerExternalID)

	if err != nil {
		status, apiErr := mapServiceError(err)
		api.RespondError(w, status, apiErr)
		return
	}

	api.RespondJSON(w, http.StatusOK, prs)
}

// mapServiceError - Ключевая функция для преобразования внутренних ошибок в HTTP-статусы
func mapServiceError(err error) (int, *api.ErrorAPI) {
	if errors.Is(err, storage.ErrTeamNotFound) || errors.Is(err, storage.ErrUserNotFound) || errors.Is(err, storage.ErrPRNotFound) {
		return http.StatusNotFound, api.NewNotFoundError(err.Error())
	}
	if errors.Is(err, storage.ErrPRExists) || errors.Is(err, storage.ErrTeamExists) {
		return http.StatusConflict, api.NewConflictError(err.Error())
	}
	if errors.Is(err, storage.ErrNoCandidate) {
		return http.StatusUnprocessableEntity, api.NewBusinessRuleError(err.Error())
	}

	if errors.Is(err, storage.ErrNotAssigned) {
		return http.StatusUnprocessableEntity, api.NewClientError("Reviewer is not currently assigned to this PR.")
	}

	return http.StatusInternalServerError, api.NewInternalError("internal server error")
}
