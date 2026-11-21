package session

import "time"

type Session struct {
	ID        int64     `json:"id"`
	MovieID   int64     `json:"movie_id"`
	HallID    int64     `json:"hall_id"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type SessionInput struct {
	MovieID  int64     `json:"movie_id"`
	HallID   int64     `json:"hall_id"`
	StartsAt time.Time `json:"starts_at"`
}
