package api

import (
	"encoding/json"
	"net/http"
)

// ErrorAPI представляет стандартизированный формат ошибки, возвращаемый клиенту.
type ErrorAPI struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

// ResponseEnvelope используется для обертывания успешного ответа (опционально, но полезно для стандартизации)
type ResponseEnvelope struct {
	Data interface{} `json:"data"`
}

// NewClientError создает ошибку для 400 Bad Request.
func NewClientError(msg string) *ErrorAPI {
	return &ErrorAPI{Message: msg, Code: "INVALID_REQUEST"}
}

// NewNotFoundError создает ошибку для 404 Not Found (например, ErrTeamNotFound).
func NewNotFoundError(msg string) *ErrorAPI {
	return &ErrorAPI{Message: msg, Code: "NOT_FOUND"}
}

// NewConflictError создает ошибку для 409 Conflict (например, ErrPRExists).
func NewConflictError(msg string) *ErrorAPI {
	return &ErrorAPI{Message: msg, Code: "CONFLICT"}
}

// NewBusinessRuleError создает ошибку для 422 Unprocessable Entity (нарушение бизнес-правила, например, ErrNoCandidate).
func NewBusinessRuleError(msg string) *ErrorAPI {
	return &ErrorAPI{Message: msg, Code: "BUSINESS_RULE_VIOLATION"}
}

// NewInternalError создает ошибку для 500 Internal Server Error.
func NewInternalError(msg string) *ErrorAPI {
	return &ErrorAPI{Message: "Internal Server Error", Code: "SERVER_ERROR"}
}

// RespondJSON пишет успешный JSON ответ с указанным HTTP-статусом.
func RespondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, NewInternalError("failed to encode response").Message, http.StatusInternalServerError)
	}
}

// RespondError пишет JSON ответ с ошибкой, используя ErrorAPI.
func RespondError(w http.ResponseWriter, status int, apiErr *ErrorAPI) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(apiErr); err != nil {
		http.Error(w, NewInternalError("failed to encode error response").Message, http.StatusInternalServerError)
	}
}
