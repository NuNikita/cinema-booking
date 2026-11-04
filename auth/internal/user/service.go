package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrInvalidInput = errors.New("invalid input")

type Service struct {
	repo *Repository
}

type RegisterInput struct {
	Username string
	Email    string
	Password string
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func validateRegisterInput(input RegisterInput) error {
	us := strings.TrimSpace(input.Username)
	if us == "" {
		return errors.New("username must not be empty")
	}

	if strings.Contains(us, "@") {
		return errors.New("username should not have @")
	}

	parsed, err := mail.ParseAddress(input.Email)

	if err != nil {
		return fmt.Errorf("parse email: %w", err)
	}

	if parsed.Address != input.Email {
		return errors.New("invalid email address")
	}

	if utf8.RuneCountInString(input.Password) < 4 {
		return errors.New("password must be at least 4 characters")
	}
	if len(input.Password) > 72 {
		return errors.New("password must be at most 72 bytes")

	}

	return nil
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (*User, error) {
	input.Username = strings.TrimSpace(input.Username)
	input.Email = strings.TrimSpace(input.Email)

	err := validateRegisterInput(input)

	if err != nil {
		return nil, fmt.Errorf("%w : %v", ErrInvalidInput, err)
	}
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &User{Email: input.Email, Username: input.Username, PasswordHash: string(hash)}

	err = s.repo.Create(ctx, user)

	if err != nil {
		return nil, err
	}

	return user, nil

}

func (s *Service) Authenticate(
	ctx context.Context,
	login string,
	password string,
) (*User, error) {
	login = strings.TrimSpace(login)

	if login == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	us, err := s.repo.GetByLogin(ctx, login)

	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("authenticate: %w", err)
	}

	hash := us.PasswordHash

	err = bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(password),
	)

	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("authenticate: %w", err)
	}

	return us, nil
}

func (s *Service) GetProfile(ctx context.Context, id int64) (*User, error) {
	return s.repo.GetByID(ctx, id)
}
