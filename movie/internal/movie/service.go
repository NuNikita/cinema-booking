package movie

import (
	"context"
	"errors"
	"fmt"
)

type Service struct {
	rep *Repository
}

func NewService(rep *Repository) *Service {
	return &Service{rep: rep}
}

var ErrInvalidInput = errors.New("invalid input")

func (s *Service) GetByID(ctx context.Context, id int64) (*Movie, error) {

	if id <= 0 {
		return nil, ErrInvalidInput
	}

	movie, err := s.rep.GetByID(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("service get by id: %w", err)
	}

	return movie, nil

}

func (s *Service) List(ctx context.Context, limit, offset int) ([]Movie, error) {

	if limit < 1 || limit > 100 || offset < 0 {
		return nil, ErrInvalidInput
	}

	movies, err := s.rep.List(ctx, limit, offset)

	if err != nil {
		return nil, err
	}

	return movies, nil

}
