package booking

import (
	"cinema-booking/booking/internal/movieclient"
	"context"
	"errors"
	"time"
)

type MovieClient interface {
	GetSession(context.Context, int64) (*movieclient.Session, error)
	ListSessionSeats(context.Context, int64) ([]movieclient.Seat, error)
}

type Service struct {
	repo        *Repository
	movieClient MovieClient
}

func NewService(repo *Repository, movieClient MovieClient) *Service {
	return &Service{repo: repo, movieClient: movieClient}
}

var ErrInvalidInput = errors.New("invalid input")
var ErrSessionNotBookable = errors.New("session is not available for booking")
var ErrSeatNotFound = errors.New("seat not found in session hall")

func (s *Service) Create(ctx context.Context, userID int64, input CreateInput) (*Booking, error) {
	if userID <= 0 || input.SessionID <= 0 || input.SeatID <= 0 {
		return nil, ErrInvalidInput
	}
	session, err := s.movieClient.GetSession(ctx, input.SessionID)
	if err != nil {
		return nil, err
	}
	if session == nil || session.ID != input.SessionID {
		return nil, movieclient.ErrMovieUnavailable
	}
	if session.Status != "published" || !session.StartsAt.After(time.Now()) {
		return nil, ErrSessionNotBookable
	}
	seats, err := s.movieClient.ListSessionSeats(ctx, input.SessionID)
	if err != nil {
		return nil, err
	}
	found := false
	for _, seat := range seats {
		if seat.ID == input.SeatID && seat.HallID == session.HallID {
			found = true
			break
		}
	}
	if !found {
		return nil, ErrSeatNotFound
	}
	if !session.StartsAt.After(time.Now()) {
		return nil, ErrSessionNotBookable
	}
	b := &Booking{UserID: userID, SessionID: input.SessionID, SeatID: input.SeatID}
	if err := s.repo.Create(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *Service) ListByUser(ctx context.Context, userID int64, limit, offset int) ([]Booking, error) {
	if userID <= 0 || limit < 1 || limit > 100 || offset < 0 {
		return nil, ErrInvalidInput
	}
	return s.repo.ListByUser(ctx, userID, limit, offset)
}

func (s *Service) GetByID(ctx context.Context, id, userID int64) (*Booking, error) {
	if id <= 0 || userID <= 0 {
		return nil, ErrInvalidInput
	}
	return s.repo.GetByID(ctx, id, userID)
}

var ErrCancellationNotAllowed = errors.New("cannot cancel booking after session starts")

func (s *Service) Cancel(ctx context.Context, id, userID int64) error {
	if id <= 0 || userID <= 0 {
		return ErrInvalidInput
	}
	b, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return err
	}
	if b.Status == "cancelled" {
		return nil
	}
	session, err := s.movieClient.GetSession(ctx, b.SessionID)
	if err != nil {
		return err
	}
	if session == nil || session.ID != b.SessionID {
		return movieclient.ErrMovieUnavailable
	}
	if !session.StartsAt.After(time.Now()) {
		return ErrCancellationNotAllowed
	}
	return s.repo.Cancel(ctx, id, userID)
}

func (s *Service) ListBookedSeats(ctx context.Context, sessionID int64) ([]int64, error) {
	if sessionID <= 0 {
		return nil, ErrInvalidInput
	}
	session, err := s.movieClient.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session == nil || session.ID != sessionID {
		return nil, movieclient.ErrMovieUnavailable
	}
	if session.Status != "published" {
		return nil, movieclient.ErrSessionNotFound
	}
	return s.repo.ListBookedSeats(ctx, sessionID)
}
