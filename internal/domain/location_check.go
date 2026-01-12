package domain

import (
	"time"
)

type LocationCheck struct {
	ID         int64     `json:"id"`
	UserID     string    `json:"user_id"`
	Latitude   float64   `json:"latitude"`
	Longitude  float64   `json:"longitude"`
	CheckedAt  time.Time `json:"checked_at"`
	IncidentID *int64    `json:"incident_id,omitempty"` // ближайший инцидент, если найден
}

type CheckLocationInput struct {
	UserID    string  `json:"user_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type CheckLocationResult struct {
	Incidents []Incident `json:"incidents"`
	InDanger  bool       `json:"in_danger"`
}

type IncidentStats struct {
	IncidentID int64 `json:"incident_id"`
	UserCount  int   `json:"user_count"`
}
