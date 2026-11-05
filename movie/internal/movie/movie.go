package movie

import "time"

type Movie struct {
	ID              int64
	Title           string
	Description     string
	DurationMinutes int
	CreatedAt       time.Time
}
