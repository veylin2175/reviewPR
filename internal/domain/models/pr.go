package models

import "time"

// PullRequest представляет собой модель запроса на слияние, используемую в системе
type PullRequest struct {
	ID                int64
	ExternalID        string `json:"pull_request_id"`
	Title             string `json:"pull_request_name"`
	AuthorID          int64
	Status            PRStatus  `json:"status"`
	CreatedAt         time.Time `json:"createdAt,omitempty"`
	UpdatedAt         time.Time
	MergedAt          *time.Time `json:"mergedAt,omitempty"`
	AssignedReviewers []string   `json:"assigned_reviewers"`
}
