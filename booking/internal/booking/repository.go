package booking

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

var ErrSeatAlreadyBooked = errors.New("seat already booked")

func (r *Repository) Create(ctx context.Context, b *Booking) error {
	q := `
	INSERT INTO bookings (user_id, session_id, seat_id)
	VALUES ($1, $2, $3)
	RETURNING id, status, created_at
`

	err := r.pool.QueryRow(ctx, q, b.UserID, b.SessionID, b.SeatID).Scan(&b.ID, &b.Status, &b.CreatedAt)

	if err != nil {
		var errPgx *pgconn.PgError

		if errors.As(err, &errPgx) && errPgx.Code == "23505" && errPgx.ConstraintName == "bookings_confirmed_session_seat_idx" {
			return ErrSeatAlreadyBooked
		}

		return fmt.Errorf("repos create scan: %w", err)
	}

	return nil

}
