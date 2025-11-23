package models

import "time"

// User представляет модель пользователя в системе, включая его внешний ID и членство в команде
type User struct {
	ID         int64
	ExternalID string `json:"user_id"`
	Name       string `json:"username"`
	TeamID     int64
	IsActive   bool `json:"is_active"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// TeamMember представляет собой DTO для добавления или обновления члена команды
type TeamMember struct {
	ExternalID string `json:"user_id"`
	Name       string `json:"username"`
	IsActive   bool   `json:"is_active"`
}
