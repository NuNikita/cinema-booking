package session

import (
	"cinema-booking/movie/internal/hall"
	"context"
	"errors"
	"time"
)

type Service struct {
	rep *Repository
}

var ErrInvalidInput = errors.New("invalid input")

func NewService(rep *Repository) *Service {
	return &Service{rep: rep}
}

func (s *Service) Create(ctx context.Context, inp SessionInput) (*Session, error) {
	if inp.MovieID <= 0 || inp.HallID <= 0 || !inp.StartsAt.After(time.Now()) {
		return nil, ErrInvalidInput
	}

	return s.rep.Create(ctx, inp)

}

func (s *Service) Update(ctx context.Context, inp SessionInput, id int64) (*Session, error) {
	if inp.MovieID <= 0 || inp.HallID <= 0 || !inp.StartsAt.After(time.Now()) || id <= 0 {
		return nil, ErrInvalidInput
	}

	return s.rep.Update(ctx, inp, id)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidInput
	}
	return s.rep.Delete(ctx, id)
}

func (s *Service) AdminList(ctx context.Context, limit, offset int) ([]Session, error) {
	if limit <= 0 || offset < 0 || limit > 100 {
		return nil, ErrInvalidInput
	}

	return s.rep.AdminList(ctx, limit, offset)
}

func (s *Service) Publish(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	return s.rep.Publish(ctx, id)
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]Session, error) {
	if limit <= 0 || offset < 0 || limit > 100 {
		return nil, ErrInvalidInput
	}

	return s.rep.List(ctx, limit, offset)
}

func (s *Service) AdminGetByID(ctx context.Context, id int64) (*Session, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}

	return s.rep.AdminGetByID(ctx, id)

}

func (s *Service) GetByID(ctx context.Context, id int64) (*Session, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}
	return s.rep.GetByID(ctx, id)
}

func (s *Service) ListSeats(ctx context.Context, id int64) ([]hall.Seat, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}
	if _, err := s.GetByID(ctx, id); err != nil {
		return nil, err
	}
	return s.rep.ListSeats(ctx, id)
}
