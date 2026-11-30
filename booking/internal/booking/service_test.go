package booking

import (
	"cinema-booking/booking/internal/movieclient"
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"testing"
	"time"
)

type movieStub struct {
	session movieclient.Session
	err     error
}

func (m *movieStub) GetSession(context.Context, int64) (*movieclient.Session, error) {
	return &m.session, m.err
}
func (m *movieStub) ListSessionSeats(context.Context, int64) ([]movieclient.Seat, error) {
	return []movieclient.Seat{{ID: 1, HallID: 1}}, m.err
}

func setupBookingTest(t *testing.T) (context.Context, *Service, *movieStub) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	if config.ConnConfig.Database != "booking_test_db" {
		t.Fatal("use booking_test_db for integration tests")
	}
	config.MaxConns = 4
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	sessionID := time.Now().UnixNano()
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, "DELETE FROM bookings WHERE session_id = $1", sessionID); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	})
	movie := &movieStub{session: movieclient.Session{ID: sessionID, HallID: 1, Status: "published", StartsAt: time.Now().Add(time.Hour)}}
	return ctx, NewService(NewRepository(pool), movie), movie
}

func mustCreate(t *testing.T, ctx context.Context, s *Service, m *movieStub) *Booking {
	t.Helper()
	b, err := s.Create(ctx, 1, CreateInput{SessionID: m.session.ID, SeatID: 1})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestConcurrentBooking(t *testing.T) {
	ctx, s, m := setupBookingTest(t)
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func(userID int64) {
			<-start
			_, err := s.Create(ctx, userID, CreateInput{SessionID: m.session.ID, SeatID: 1})
			results <- err
		}(int64(i + 1))
	}
	close(start)
	success, conflict := 0, 0
	for i := 0; i < 2; i++ {
		err := <-results
		switch {
		case err == nil:
			success++
		case errors.Is(err, ErrSeatAlreadyBooked):
			conflict++
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", success, conflict)
	}
	var count int
	if err := s.repo.pool.QueryRow(ctx, "SELECT count(*) FROM bookings WHERE session_id=$1 AND status='confirmed'", m.session.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected 1 active booking, got %d", count)
	}
}

func TestCancelAndRebook(t *testing.T) {
	ctx, s, m := setupBookingTest(t)
	b := mustCreate(t, ctx, s, m)
	if err := s.Cancel(ctx, b.ID, 1); err != nil {
		t.Fatal(err)
	}
	m.err = movieclient.ErrMovieUnavailable
	if err := s.Cancel(ctx, b.ID, 1); err != nil {
		t.Fatalf("repeat cancellation: %v", err)
	}
	m.err = nil
	seats, err := s.ListBookedSeats(ctx, m.session.ID)
	if err != nil || seats == nil || len(seats) != 0 {
		t.Fatalf("expected empty seats: %v, %v", seats, err)
	}
	next := mustCreate(t, ctx, s, m)
	if next.ID == b.ID {
		t.Fatal("rebooking must create a new row")
	}
	old, err := s.GetByID(ctx, b.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if old.Status != "cancelled" || next.Status != "confirmed" {
		t.Fatalf("unexpected statuses: %s, %s", old.Status, next.Status)
	}
	seats, err = s.ListBookedSeats(ctx, m.session.ID)
	if err != nil || len(seats) != 1 || seats[0] != 1 {
		t.Fatalf("expected booked seat 1: %v, %v", seats, err)
	}
}

func TestBookingOwnership(t *testing.T) {
	ctx, s, m := setupBookingTest(t)
	b := mustCreate(t, ctx, s, m)
	if _, err := s.GetByID(ctx, b.ID, 2); !errors.Is(err, ErrBookingNotFound) {
		t.Fatalf("foreign read: %v", err)
	}
	if err := s.Cancel(ctx, b.ID, 2); !errors.Is(err, ErrBookingNotFound) {
		t.Fatalf("foreign cancel: %v", err)
	}
	// Also verify the repository enforces ownership independently of the service.
	if err := s.repo.Cancel(ctx, b.ID, 2); !errors.Is(err, ErrBookingNotFound) {
		t.Fatalf("repository foreign cancel: %v", err)
	}
	stored, err := s.GetByID(ctx, b.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != "confirmed" {
		t.Fatal("foreign cancellation changed booking")
	}
	list, err := s.ListByUser(ctx, 2, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range list {
		if item.UserID != 2 {
			t.Fatal("list exposes another user's booking")
		}
	}
}

func TestRejectedBookingOperations(t *testing.T) {
	for _, scenario := range []string{"movie unavailable", "session started"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, s, m := setupBookingTest(t)
			b := mustCreate(t, ctx, s, m)
			createErr, cancelErr := error(movieclient.ErrMovieUnavailable), error(movieclient.ErrMovieUnavailable)
			if scenario == "movie unavailable" {
				m.err = movieclient.ErrMovieUnavailable
			} else {
				m.session.StartsAt = time.Now().Add(-time.Minute)
				createErr, cancelErr = ErrSessionNotBookable, ErrCancellationNotAllowed
			}
			if _, err := s.Create(ctx, 1, CreateInput{SessionID: m.session.ID, SeatID: 1}); !errors.Is(err, createErr) {
				t.Fatalf("create: %v", err)
			}
			if err := s.Cancel(ctx, b.ID, 1); !errors.Is(err, cancelErr) {
				t.Fatalf("cancel: %v", err)
			}
			stored, err := s.GetByID(ctx, b.ID, 1)
			if err != nil {
				t.Fatal(err)
			}
			if stored.Status != "confirmed" {
				t.Fatal("rejected cancellation changed status")
			}
			var count int
			if err := s.repo.pool.QueryRow(ctx, "SELECT count(*) FROM bookings WHERE session_id=$1", m.session.ID).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("rejected creation changed rows: %d", count)
			}
		})
	}
}
