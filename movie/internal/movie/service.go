package movie

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type Service struct {
	rep *Repository
}

func NewService(rep *Repository) *Service {
	return &Service{rep: rep}
}

type CreateInput struct {
	Title           string
	Description     string
	DurationMinutes int
}

var ErrInvalidInput = errors.New("invalid input")

func (s *Service) Create(ctx context.Context, input CreateInput) (*Movie, error) {
	title := strings.TrimSpace(input.Title)

	if title == "" || input.DurationMinutes < 1 {
		return nil, ErrInvalidInput
	}

	movie := &Movie{Title: title, Description: input.Description, DurationMinutes: input.DurationMinutes}

	err := s.rep.Create(ctx, movie)

	if err != nil {
		return nil, err
	}

	return movie, nil

}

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
