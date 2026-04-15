package model

import "time"

// WeatherEvent represents a single weather observation.
type WeatherEvent struct {
	ID           int64     `json:"id"`
	EventTime    time.Time `json:"time"`
	Municipality string    `json:"municipality"`
	Temperature  float64   `json:"temperature"`
	Conditions   string    `json:"conditions"`
	CreatedAt    time.Time `json:"created_at"`
}

// CreateWeatherEventInput carries the validated payload for a new event.
type CreateWeatherEventInput struct {
	EventTime    time.Time `json:"time"`
	Municipality string    `json:"municipality"`
	Temperature  float64   `json:"temperature"`
	Conditions   string    `json:"conditions"`
}

// ListFilter holds optional query parameters for listing events.
type ListFilter struct {
	Municipality string
	Limit        int
	Offset       int
}
