package hall

import (
	"context"
	"errors"
	"strings"
)

type Service struct {
	rep *Repository
}

func NewService(rep *Repository) *Service {
	return &Service{rep: rep}
}

type CreateInput struct {
	Name        string `json:"name"`
	RowsCount   int    `json:"rows_count"`
	SeatsPerRow int    `json:"seats_per_row"`
}

var ErrInvalidInput = errors.New("invalid input")

func (s *Service) Create(ctx context.Context, input CreateInput) (*Hall, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || input.RowsCount < 1 || input.SeatsPerRow < 1 ||
		input.RowsCount > 30 || input.SeatsPerRow > 30 {
		return nil, ErrInvalidInput
	}

	hall := &Hall{Name: name}

	err := s.rep.Create(ctx, hall, input.RowsCount, input.SeatsPerRow)

	if err != nil {
		return nil, err
	}

	return hall, nil

}

func (s *Service) GetHallByID(ctx context.Context, hallID int64) (*Hall, error) {
	if hallID <= 0 {
		return nil, ErrInvalidInput
	}
	return s.rep.GetHallByID(ctx, hallID)

}
func (s *Service) ListHalls(ctx context.Context) ([]Hall, error) {
	return s.rep.ListHalls(ctx)
}
func (s *Service) ListSeats(ctx context.Context, hallID int64) ([]Seat, error) {
	_, err := s.GetHallByID(ctx, hallID)

	if err != nil {
		return nil, err
	}

	return s.rep.ListSeats(ctx, hallID)
}
