package models

import "time"

// Team представляет модель команды разработчиков
type Team struct {
	ID        int64
	Name      string `json:"team_name"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Members   []TeamMember `json:"members,omitempty"`
}
