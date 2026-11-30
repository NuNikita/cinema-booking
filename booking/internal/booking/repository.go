package booking

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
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

var ErrBookingNotFound = errors.New("booking not found")

func (r *Repository) ListByUser(ctx context.Context, userID int64, limit, offset int) ([]Booking, error) {
	query := `
	SELECT id, user_id, session_id, seat_id, status, created_at
	FROM bookings
	WHERE user_id = $1
	ORDER BY created_at DESC, id DESC
	LIMIT $2 OFFSET $3`
	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list bookings: %w", err)
	}
	defer rows.Close()
	bookings := make([]Booking, 0)
	for rows.Next() {
		var b Booking
		if err := rows.Scan(&b.ID, &b.UserID, &b.SessionID, &b.SeatID, &b.Status, &b.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		bookings = append(bookings, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bookings: %w", err)
	}
	return bookings, nil
}

func (r *Repository) GetByID(ctx context.Context, id, userID int64) (*Booking, error) {
	query := `
	SELECT id, user_id, session_id, seat_id, status, created_at
	FROM bookings
	WHERE id = $1 AND user_id = $2`
	var b Booking
	err := r.pool.QueryRow(ctx, query, id, userID).Scan(&b.ID, &b.UserID, &b.SessionID, &b.SeatID, &b.Status, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrBookingNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get booking: %w", err)
	}
	return &b, nil
}

func (r *Repository) Cancel(ctx context.Context, id, userID int64) error {
	const query = `UPDATE bookings SET status = 'cancelled' WHERE id = $1 AND user_id = $2`
	result, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("cancel booking: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrBookingNotFound
	}
	return nil
}

func (r *Repository) ListBookedSeats(ctx context.Context, sessionID int64) ([]int64, error) {
	const query = `SELECT seat_id FROM bookings
 WHERE session_id = $1 AND status = 'confirmed' ORDER BY seat_id`
	rows, err := r.pool.Query(ctx, query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("list booked seats: %w", err)
	}
	defer rows.Close()
	seats := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan booked seat: %w", err)
		}
		seats = append(seats, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate booked seats: %w", err)
	}
	return seats, nil
}
