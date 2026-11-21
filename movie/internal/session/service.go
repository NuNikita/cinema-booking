package session

import (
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
