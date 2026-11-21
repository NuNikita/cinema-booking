package session

import (
	"cinema-booking/movie/internal/hall"
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

var ErrHallNotFound = errors.New("hall not found")
var ErrMovieNotFound = errors.New("movie not found")
var ErrScheduleConflict = errors.New("session overlaps another session")
var ErrSessionStarted = errors.New("session has already started")
var ErrSessionNotFound = errors.New("session not found")
var ErrSessionPublished = errors.New("session is published")

func (r *Repository) Create(ctx context.Context, input SessionInput) (*Session, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})

	if err != nil {
		return nil, fmt.Errorf("begin session creation: %w", err)
	}

	defer func() {
		rctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := tx.Rollback(rctx)
		if err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("session create / rollback: %v", err)
		}
	}()

	q1 := `
	SELECT id
	FROM halls
	WHERE id = $1
	FOR UPDATE
`
	var hallID int64
	err = tx.QueryRow(ctx, q1, input.HallID).Scan(&hallID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrHallNotFound
		}
		return nil, fmt.Errorf("lock hall: %w", err)
	}

	var duration int

	q2 := `
	SELECT duration_minutes
	FROM movies
	WHERE id = $1
	FOR SHARE
`
	err = tx.QueryRow(ctx, q2, input.MovieID).Scan(&duration)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMovieNotFound
		}
		return nil, fmt.Errorf("read movie duration: %w", err)
	}

	startsAt := input.StartsAt
	endsAt := input.StartsAt.Add(time.Duration(duration) * time.Minute)

	var conflict bool

	q3 := `
	SELECT EXISTS (
		SELECT 1
		FROM sessions
		WHERE hall_id = $1
		AND starts_at < $2
		AND ends_at > $3
)
`
	err = tx.QueryRow(ctx, q3, input.HallID, endsAt, startsAt).Scan(&conflict)

	if err != nil {
		return nil, fmt.Errorf("check schedule conflict: %w", err)
	}

	if conflict {
		return nil, ErrScheduleConflict
	}

	q4 := `
	INSERT INTO sessions (movie_id, hall_id, starts_at, ends_at)
	VALUES ($1, $2, $3, $4)
	RETURNING id, status, created_at
`
	var session Session

	err = tx.QueryRow(ctx, q4, input.MovieID, input.HallID, startsAt, endsAt).Scan(&session.ID,
		&session.Status, &session.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert session: %w", err)
	}

	session.MovieID = input.MovieID
	session.HallID = input.HallID
	session.StartsAt = startsAt
	session.EndsAt = endsAt

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit session creation: %w", err)
	}

	return &session, nil
}

func (r *Repository) Update(ctx context.Context, inp SessionInput, id int64) (*Session, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return nil, fmt.Errorf("begin session update: %w", err)
	}

	defer func() {
		rctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := tx.Rollback(rctx)
		if err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("session update / rollback: %v", err)
		}
	}()

	q1 := `
	SELECT hall_id, status
	FROM sessions
	WHERE id = $1
	FOR UPDATE
`
	var oldHallID int64
	var status string
	err = tx.QueryRow(ctx, q1, id).Scan(&oldHallID, &status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, fmt.Errorf("lock session: %w", err)
	}

	if status != "draft" {
		return nil, ErrSessionPublished
	}

	q2 := `
	SELECT id
	FROM halls
	WHERE id = $1
	FOR UPDATE
`
	firstHallID := min(oldHallID, inp.HallID)
	secondHallID := max(oldHallID, inp.HallID)
	hallIDs := []int64{firstHallID}
	if firstHallID != secondHallID {
		hallIDs = append(hallIDs, secondHallID)
	}

	for _, idToLock := range hallIDs {
		var hallID int64
		err = tx.QueryRow(ctx, q2, idToLock).Scan(&hallID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrHallNotFound
			}
			return nil, fmt.Errorf("lock hall: %w", err)
		}
	}

	q3 := `
	SELECT duration_minutes
	FROM movies
	WHERE id = $1
	FOR SHARE
`
	var duration int
	err = tx.QueryRow(ctx, q3, inp.MovieID).Scan(&duration)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMovieNotFound
		}
		return nil, fmt.Errorf("read movie duration: %w", err)
	}

	startsAt := inp.StartsAt
	endsAt := startsAt.Add(time.Duration(duration) * time.Minute)

	q4 := `
	SELECT EXISTS (
		SELECT 1
		FROM sessions
		WHERE hall_id = $1
		  AND starts_at < $2
		  AND ends_at > $3
		  AND id <> $4
	)
`
	var conflict bool
	err = tx.QueryRow(ctx, q4, inp.HallID, endsAt, startsAt, id).Scan(&conflict)
	if err != nil {
		return nil, fmt.Errorf("check schedule conflict: %w", err)
	}
	if conflict {
		return nil, ErrScheduleConflict
	}

	q5 := `
	UPDATE sessions
	SET movie_id = $1, hall_id = $2, starts_at = $3, ends_at = $4
	WHERE id = $5 AND status = 'draft'
	RETURNING created_at, status
`
	var session Session
	err = tx.QueryRow(ctx, q5, inp.MovieID, inp.HallID, startsAt, endsAt, id).
		Scan(&session.CreatedAt, &session.Status)
	if err != nil {
		return nil, fmt.Errorf("update session: %w", err)
	}

	session.ID = id
	session.MovieID = inp.MovieID
	session.HallID = inp.HallID
	session.StartsAt = startsAt
	session.EndsAt = endsAt

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit session update: %w", err)
	}

	return &session, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	q1 := `
	DELETE FROM sessions
	WHERE id = $1 AND status = 'draft'
`
	res, err := r.pool.Exec(ctx, q1, id)

	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	if res.RowsAffected() > 0 {
		return nil
	}

	q2 := `
	SELECT EXISTS(
	SELECT 1
	FROM sessions
	WHERE id = $1 AND status = 'published')
`

	var published bool

	err = r.pool.QueryRow(ctx, q2, id).Scan(&published)

	if err != nil {
		return fmt.Errorf("check published session: %w", err)
	}

	if published {
		return ErrSessionPublished
	}

	return ErrSessionNotFound

}

func (r *Repository) AdminList(ctx context.Context, limit, offset int) ([]Session, error) {
	q := `
	SELECT id, movie_id, hall_id, starts_at,
    ends_at, status, created_at
	FROM sessions
	ORDER BY id
	LIMIT $1 OFFSET $2
`
	rows, err := r.pool.Query(ctx, q, limit, offset)

	if err != nil {
		return nil, fmt.Errorf("session adm list query: %w", err)
	}

	defer rows.Close()

	var sessions = make([]Session, 0)

	for rows.Next() {
		var session Session

		err := rows.Scan(
			&session.ID,
			&session.MovieID,
			&session.HallID,
			&session.StartsAt,
			&session.EndsAt,
			&session.Status,
			&session.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("session adm list scan: %w", err)
		}

		sessions = append(sessions, session)

	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("session rows err: %w", rows.Err())
	}

	return sessions, nil

}

func (r *Repository) Publish(ctx context.Context, id int64) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("session publish begin tx: %w", err)
	}

	defer func() {
		rctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		defer cancel()

		if err := tx.Rollback(rctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("roll back publish: %v", err)
		}

	}()

	q1 := `
	SELECT status, starts_at
	FROM sessions
	WHERE id = $1
	FOR UPDATE
`
	var status string
	var startsAt time.Time
	err = tx.QueryRow(ctx, q1, id).Scan(&status, &startsAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSessionNotFound
		}
		return fmt.Errorf("publish query row: %w", err)
	}

	if status == "published" {
		return nil
	}

	if !startsAt.After(time.Now()) {
		return ErrSessionStarted
	}

	q2 := `
	UPDATE sessions
	SET status = 'published'
	WHERE id = $1
`
	_, err = tx.Exec(ctx, q2, id)

	if err != nil {
		return fmt.Errorf("publish query 2: %w", err)
	}

	err = tx.Commit(ctx)

	if err != nil {
		return fmt.Errorf("publish commit: %w", err)
	}

	return nil

}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]Session, error) {
	q := `
	SELECT id, movie_id, hall_id, starts_at,
    ends_at, status, created_at
	FROM sessions
	WHERE status = 'published'
	ORDER BY id
	LIMIT $1 OFFSET $2
`
	rows, err := r.pool.Query(ctx, q, limit, offset)

	if err != nil {
		return nil, fmt.Errorf("session list query: %w", err)
	}

	defer rows.Close()

	var sessions = make([]Session, 0)

	for rows.Next() {
		var session Session

		err := rows.Scan(
			&session.ID,
			&session.MovieID,
			&session.HallID,
			&session.StartsAt,
			&session.EndsAt,
			&session.Status,
			&session.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("session list scan: %w", err)
		}

		sessions = append(sessions, session)

	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("session rows err: %w", rows.Err())
	}

	return sessions, nil
}

func (r *Repository) AdminGetByID(ctx context.Context, id int64) (*Session, error) {
	q := `
	SELECT id, movie_id, hall_id, starts_at,
    ends_at, status, created_at
	FROM sessions
	WHERE id = $1
`
	var session Session
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&session.ID,
		&session.MovieID,
		&session.HallID,
		&session.StartsAt,
		&session.EndsAt,
		&session.Status,
		&session.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, fmt.Errorf("adm get by id query row: %w", err)
	}

	return &session, nil

}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Session, error) {
	q := `
	SELECT id, movie_id, hall_id, starts_at,
    ends_at, status, created_at
	FROM sessions
	WHERE id = $1
`
	var session Session
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&session.ID,
		&session.MovieID,
		&session.HallID,
		&session.StartsAt,
		&session.EndsAt,
		&session.Status,
		&session.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, fmt.Errorf("adm get by id query row: %w", err)
	}

	if session.Status == "draft" {
		return nil, ErrSessionNotFound
	}

	return &session, nil

}

func (r *Repository) ListSeats(ctx context.Context, id int64) ([]hall.Seat, error) {
	q := `
	SELECT s.id, s.hall_id, s.row_number, s.seat_number
	FROM sessions AS sess
	INNER JOIN seats AS s
	ON sess.hall_id = s.hall_id
	WHERE sess.id = $1 AND sess.status = 'published'
	ORDER BY s.row_number, s.seat_number
`
	rows, err := r.pool.Query(ctx, q, id)

	if err != nil {
		return nil, fmt.Errorf("query session seats: %w", err)
	}
	defer rows.Close()

	seats := make([]hall.Seat, 0)

	for rows.Next() {
		var seat hall.Seat

		err := rows.Scan(&seat.ID, &seat.HallID, &seat.RowNumber, &seat.SeatNumber)

		if err != nil {
			return nil, fmt.Errorf("scan rows get seats: %w", err)
		}

		seats = append(seats, seat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows get seats: %w", err)
	}

	return seats, nil

}
