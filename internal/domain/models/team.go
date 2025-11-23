package models

import "time"

type Team struct {
	ID        int64
	Name      string `json:"team_name"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Members   []TeamMember `json:"members,omitempty"`
}
