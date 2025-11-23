package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"reviewPR/internal/domain/models"
)

// ServiceProvider определяет минимальный набор методов Service Layer,
// которые нужны всем нашим HTTP-обработчикам.
type ServiceProvider interface {
	HandleCreateTeam(ctx context.Context, name string) (int64, error)
	HandleAddTeamMember(ctx context.Context, teamName string, externalID string, name string) (*models.User, error)

	HandleCreatePR(ctx context.Context, authorExternalID string, prTitle string, prExternalID string, teamName string) (*models.PullRequest, error)
	HandleMarkPRMerged(ctx context.Context, prExternalID string) (*models.PullRequest, error)
	HandleReplaceReviewer(ctx context.Context, prExternalID string, oldReviewerExternalID string) (*models.PullRequest, error)
	HandleGetReviewingPRs(ctx context.Context, reviewerExternalID string) ([]models.PullRequest, error)
}

// Handler структура, которая будет содержать зависимости (Service Layer)
type Handler struct {
	service ServiceProvider
	log     *slog.Logger
}

// NewHandler создает новый экземпляр HTTP Handler
func NewHandler(service ServiceProvider, log *slog.Logger) *Handler {
	return &Handler{
		service: service,
		log:     log,
	}
}

// APIError представляет стандартизированный формат ошибки для JSON-ответа
type APIError struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"`
}

// successResponse представляет структуру для успешного ответа
type successResponse struct {
	Data interface{} `json:"data"`
}

// utility.go: Вспомогательные функции (JSON Helpers)
// В реальном проекте, эти функции должны быть в отдельном пакете (e.g., internal/lib/http)
func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	// ... (функция для записи JSON ответа)
}

func respondError(w http.ResponseWriter, status int, err error) {
	// ... (функция для записи JSON ошибки)
}
