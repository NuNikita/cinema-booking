package hall

import "time"

type Hall struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Seat struct {
	ID         int64 `json:"id"`
	HallID     int64 `json:"hall_id"`
	RowNumber  int   `json:"row_number"`
	SeatNumber int   `json:"seat_number"`
}
