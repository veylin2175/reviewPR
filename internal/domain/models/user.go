package models

import "time"

type User struct {
	ID         int64
	ExternalID string `json:"user_id"`
	Name       string `json:"username"`
	TeamID     int64  // Внутренний ID команды
	IsActive   bool   `json:"is_active"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type TeamMember struct {
	ExternalID string `json:"user_id"`
	Name       string `json:"username"`
	IsActive   bool   `json:"is_active"`
}
