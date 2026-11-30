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
