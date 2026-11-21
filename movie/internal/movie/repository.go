package movie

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

var ErrMovieNotFound = errors.New("movie not found")
var ErrMovieInUse = errors.New("movie is used by sessions")

func (r *Repository) Create(ctx context.Context, movie *Movie) error {

	const query = `
	INSERT INTO movies (title, description, duration_minutes)
	VALUES ($1, $2, $3)
	RETURNING id, created_at
`

	err := r.pool.QueryRow(ctx, query, movie.Title, movie.Description,
		movie.DurationMinutes).Scan(&movie.ID, &movie.CreatedAt)
	if err != nil {
		return fmt.Errorf("create movie: %w", err)
	}

	return nil
}

func (r *Repository) Update(ctx context.Context, movie *Movie) error {
	const query = `
	UPDATE movies
	SET title = $1,
	    description = $2,
	    duration_minutes = $3
	WHERE id = $4
	RETURNING created_at;
`
	err := r.pool.QueryRow(ctx, query, movie.Title, movie.Description, movie.DurationMinutes, movie.ID).Scan(&movie.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMovieNotFound
		}
		return fmt.Errorf("update repository: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `
	DELETE FROM movies
	WHERE id = $1;
`
	res, err := r.pool.Exec(ctx, query, id)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrMovieInUse
		}
		return fmt.Errorf("delete repository: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrMovieNotFound
	}

	return nil

}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Movie, error) {
	const query = `
	SELECT id, title, description, duration_minutes, created_at
	FROM movies
	WHERE id = $1
`
	movie := Movie{}

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&movie.ID,
		&movie.Title,
		&movie.Description,
		&movie.DurationMinutes,
		&movie.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMovieNotFound
		}
		return nil, fmt.Errorf("get by id movie: %w", err)
	}

	return &movie, nil
}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]Movie, error) {
	const query = `
	SELECT id, title, description, duration_minutes, created_at
	FROM movies
	ORDER BY id
	LIMIT $1 OFFSET $2
`
	rows, err := r.pool.Query(ctx, query, limit, offset)

	if err != nil {
		return nil, fmt.Errorf("list movie sql query: %w", err)
	}

	defer rows.Close()

	movies := make([]Movie, 0)

	for rows.Next() {
		movie := Movie{}

		err := rows.Scan(
			&movie.ID,
			&movie.Title,
			&movie.Description,
			&movie.DurationMinutes,
			&movie.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("list movie for rows: %w", err)
		}
		movies = append(movies, movie)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("list movie rows err: %w", rows.Err())
	}

	return movies, nil
}
