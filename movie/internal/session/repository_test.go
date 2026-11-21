package session

import (
	"context"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCreateConcurrentSessions(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)

	t.Cleanup(cancel)

	pool, err := pgxpool.New(ctx, databaseURL)

	if err != nil {
		t.Fatalf("create pool: %v", err)
	}

	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connect to test database: %v", err)
	}

	repo := NewRepository(pool)

	name := "concurrent_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	var movieID, hallID int64

	err = pool.QueryRow(ctx, `
    INSERT INTO movies (title, duration_minutes)
    VALUES ($1, 120)
    RETURNING id
`, name).Scan(&movieID)
	if err != nil {
		t.Fatalf("insert test movie: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if _, err := pool.Exec(ctx, "DELETE FROM movies WHERE id = $1", movieID); err != nil {
			t.Errorf("delete test movie: %v", err)
		}
	})

	err = pool.QueryRow(ctx, `
    INSERT INTO halls (name)
    VALUES ($1)
    RETURNING id
`, name).Scan(&hallID)
	if err != nil {
		t.Fatalf("insert test hall: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if _, err := pool.Exec(ctx, "DELETE FROM sessions WHERE hall_id = $1", hallID); err != nil {
			t.Errorf("delete test sessions: %v", err)
			return
		}

		if _, err := pool.Exec(ctx, "DELETE FROM halls WHERE id = $1", hallID); err != nil {
			t.Errorf("delete test hall: %v", err)
		}
	})

	input := SessionInput{
		MovieID:  movieID,
		HallID:   hallID,
		StartsAt: time.Now().Add(24 * time.Hour).Truncate(time.Second),
	}

	start := make(chan struct{})
	results := make(chan error, 2)

	for i := 0; i < 2; i++ {
		go func() {
			<-start
			_, err := repo.Create(ctx, input)
			results <- err
		}()
	}
	close(start)

	success := 0
	conflict := 0
	for i := 0; i < 2; i++ {
		e := <-results

		switch {
		case e == nil:
			success++
		case errors.Is(e, ErrScheduleConflict):
			conflict++
		default:
			t.Errorf("unexpected create error: %v", e)
		}

	}

	if success != 1 || conflict != 1 {
		t.Fatalf("expected 1 success and 1 conflict, got %d successes and %d conflicts", success, conflict)
	}

	q := `
	SELECT COUNT(*)
	FROM sessions
	WHERE hall_id = $1
`

	var res int

	err = pool.QueryRow(ctx, q, hallID).Scan(&res)

	if err != nil {
		t.Fatalf("query count: %v", err)
	}

	if res != 1 {
		t.Fatalf("expected 1 session, got %d", res)
	}

}

func TestCreateSessionOverlap(t *testing.T) {
	cases := []struct {
		name      string
		offset    time.Duration
		otherHall bool
		wantErr   error
	}{
		{"overlap at end", time.Hour, false, ErrScheduleConflict},
		{"overlap at beginning", -time.Hour, false, ErrScheduleConflict},
		{"adjacent session", 2 * time.Hour, false, nil},
		{"same time in another hall", 0, true, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, pool, repo, movieID, hallID := setupSessionTest(t)
			base := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
			input := SessionInput{MovieID: movieID, HallID: hallID, StartsAt: base}
			if _, err := repo.Create(ctx, input); err != nil {
				t.Fatalf("create initial session: %v", err)
			}

			if tc.otherHall {
				input.HallID = createTestHall(t, ctx, pool)
			}
			input.StartsAt = base.Add(tc.offset)
			created, err := repo.Create(ctx, input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("create session: expected %v, got %v", tc.wantErr, err)
			}
			if tc.wantErr == nil {
				if created == nil {
					t.Fatal("create returned nil session")
				}
				stored, err := repo.AdminGetByID(ctx, created.ID)
				if err != nil {
					t.Fatalf("read created session: %v", err)
				}
				assertSessionState(t, stored, input, "draft")
			}

			var count int
			if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM sessions WHERE movie_id = $1", movieID).Scan(&count); err != nil {
				t.Fatalf("count sessions: %v", err)
			}
			wantCount := 1
			if tc.wantErr == nil {
				wantCount = 2
			}
			if count != wantCount {
				t.Fatalf("expected %d sessions, got %d", wantCount, count)
			}
		})
	}
}

func TestUpdateSession(t *testing.T) {
	cases := []struct {
		name      string
		offset    time.Duration
		published bool
		wantErr   error
	}{
		{"update draft overlapping its old time", time.Hour, false, nil},
		{"reject schedule conflict", 3 * time.Hour, false, ErrScheduleConflict},
		{"reject published session", time.Hour, true, ErrSessionPublished},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _, repo, movieID, hallID := setupSessionTest(t)
			base := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
			original := SessionInput{MovieID: movieID, HallID: hallID, StartsAt: base}
			created, err := repo.Create(ctx, original)
			if err != nil {
				t.Fatalf("create initial session: %v", err)
			}
			neighbor := original
			neighbor.StartsAt = base.Add(4 * time.Hour)
			if _, err := repo.Create(ctx, neighbor); err != nil {
				t.Fatalf("create neighboring session: %v", err)
			}
			status := "draft"
			if tc.published {
				if err := repo.Publish(ctx, created.ID); err != nil {
					t.Fatalf("publish fixture session: %v", err)
				}
				status = "published"
			}

			input := original
			input.StartsAt = base.Add(tc.offset)
			updated, err := repo.Update(ctx, input, created.ID)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("update session: expected %v, got %v", tc.wantErr, err)
			}
			want := original
			if tc.wantErr == nil {
				want = input
				if updated == nil || updated.ID != created.ID {
					t.Fatalf("update returned unexpected session: %+v", updated)
				}
				assertSessionState(t, updated, want, status)
			}

			// Re-read the row: rejected updates must leave the stored session unchanged.
			stored, err := repo.AdminGetByID(ctx, created.ID)
			if err != nil {
				t.Fatalf("read updated session: %v", err)
			}
			assertSessionState(t, stored, want, status)
			if !stored.CreatedAt.Equal(created.CreatedAt) {
				t.Fatal("update changed created_at")
			}
		})
	}
}

func assertSessionState(t *testing.T, got *Session, want SessionInput, status string) {
	t.Helper()
	if got.MovieID != want.MovieID || got.HallID != want.HallID ||
		!got.StartsAt.Equal(want.StartsAt) || !got.EndsAt.Equal(want.StartsAt.Add(2*time.Hour)) ||
		got.Status != status {
		t.Fatalf("unexpected session: %+v; expected input %+v, duration 120 minutes, status %s", got, want, status)
	}
}

func createTestHall(t *testing.T, ctx context.Context, pool *pgxpool.Pool) int64 {
	t.Helper()
	name := "other_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	var id int64
	if err := pool.QueryRow(ctx, "INSERT INTO halls (name) VALUES ($1) RETURNING id", name).Scan(&id); err != nil {
		t.Fatalf("insert second hall: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(ctx, "DELETE FROM sessions WHERE hall_id = $1", id); err != nil {
			t.Errorf("delete second hall sessions: %v", err)
			return
		}
		if _, err := pool.Exec(ctx, "DELETE FROM halls WHERE id = $1", id); err != nil {
			t.Errorf("delete second hall: %v", err)
		}
	})
	return id
}

func setupSessionTest(t *testing.T) (context.Context, *pgxpool.Pool, *Repository, int64, int64) {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)

	t.Cleanup(cancel)

	pool, err := pgxpool.New(ctx, databaseURL)

	if err != nil {
		t.Fatalf("create pool: %v", err)
	}

	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connect to test database: %v", err)
	}

	repo := NewRepository(pool)

	name := "concurrent_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	var movieID, hallID int64

	err = pool.QueryRow(ctx, `
    INSERT INTO movies (title, duration_minutes)
    VALUES ($1, 120)
    RETURNING id
`, name).Scan(&movieID)
	if err != nil {
		t.Fatalf("insert test movie: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if _, err := pool.Exec(ctx, "DELETE FROM movies WHERE id = $1", movieID); err != nil {
			t.Errorf("delete test movie: %v", err)
		}
	})

	err = pool.QueryRow(ctx, `
    INSERT INTO halls (name)
    VALUES ($1)
    RETURNING id
`, name).Scan(&hallID)
	if err != nil {
		t.Fatalf("insert test hall: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if _, err := pool.Exec(ctx, "DELETE FROM sessions WHERE hall_id = $1", hallID); err != nil {
			t.Errorf("delete test sessions: %v", err)
			return
		}

		if _, err := pool.Exec(ctx, "DELETE FROM halls WHERE id = $1", hallID); err != nil {
			t.Errorf("delete test hall: %v", err)
		}
	})

	return ctx, pool, repo, movieID, hallID
}
