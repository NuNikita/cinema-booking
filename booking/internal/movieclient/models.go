package movieclient

import "time"

type Session struct {
	ID       int64     `json:"id"`
	HallID   int64     `json:"hall_id"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Status   string    `json:"status"`
}

type Seat struct {
	ID         int64 `json:"id"`
	HallID     int64 `json:"hall_id"`
	RowNumber  int   `json:"row_number"`
	SeatNumber int   `json:"seat_number"`
}
