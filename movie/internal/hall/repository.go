package hall

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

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

var ErrHallNotFound = errors.New("hall not found")
var ErrHallAlreadyExists = errors.New("hall already exists")

func (r *Repository) Create(
	ctx context.Context,
	hall *Hall,
	rowsCount int,
	seatsPerRow int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin hall creation: %w", err)
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err := tx.Rollback(rollbackCtx)
		if err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("create rollback: %v", err)
		}
	}()

	var hallID int64
	var createdAt time.Time

	q1 := `
	INSERT INTO halls (name)
	VALUES ($1)
	RETURNING id, created_at;
	`

	err = tx.QueryRow(ctx, q1, hall.Name).Scan(&hallID, &createdAt)

	var pgxErr *pgconn.PgError

	if err != nil {
		if errors.As(err, &pgxErr) && pgxErr.Code == "23505" {
			return ErrHallAlreadyExists
		}
		return fmt.Errorf("insert hall: %w", err)
	}

	for rw := range rowsCount {
		for s := range seatsPerRow {

			q2 := `
			INSERT INTO seats (hall_id, row_number, seat_number)
			VALUES ($1, $2, $3);
			`

			_, err := tx.Exec(ctx, q2, hallID, rw+1, s+1)

			if err != nil {
				return fmt.Errorf("insert seat: %w", err)
			}

		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit create: %w", err)
	}

	hall.ID = hallID
	hall.CreatedAt = createdAt

	return nil

}

func (r *Repository) GetHallByID(ctx context.Context, id int64) (*Hall, error) {
	var hall Hall
	hall.ID = id
	q := `
	SELECT name, created_at
	FROM halls
	WHERE id = $1;
`
	err := r.pool.QueryRow(ctx, q, id).Scan(&hall.Name, &hall.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrHallNotFound
		}
		return nil, fmt.Errorf("get by id: %w", err)
	}

	return &hall, nil

}

func (r *Repository) ListHalls(ctx context.Context) ([]Hall, error) {
	q := `
	SELECT id, name, created_at
	FROM halls
	ORDER BY id;
	`

	rows, err := r.pool.Query(ctx, q)

	if err != nil {
		return nil, fmt.Errorf("query list halls: %w", err)
	}

	defer rows.Close()

	var halls = make([]Hall, 0)

	for rows.Next() {
		var hall Hall
		err := rows.Scan(&hall.ID, &hall.Name, &hall.CreatedAt)

		if err != nil {
			return nil, fmt.Errorf("scan list halls: %w", err)
		}

		halls = append(halls, hall)

	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("list halls rows err: %w", rows.Err())
	}

	return halls, nil

}

func (r *Repository) ListSeats(ctx context.Context, hallID int64) ([]Seat, error) {
	q := `
	SELECT id, row_number, seat_number
	FROM seats
	WHERE hall_id = $1
	ORDER BY row_number, seat_number;

`
	rows, err := r.pool.Query(ctx, q, hallID)
	if err != nil {
		return nil, fmt.Errorf("query list seats: %w", err)
	}

	defer rows.Close()

	var seats = make([]Seat, 0)

	for rows.Next() {
		var seat Seat
		err := rows.Scan(&seat.ID, &seat.RowNumber, &seat.SeatNumber)

		if err != nil {
			return nil, fmt.Errorf("scan list seats: %w", err)
		}

		seat.HallID = hallID

		seats = append(seats, seat)

	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("list seats rows err: %w", rows.Err())
	}

	return seats, nil

}
