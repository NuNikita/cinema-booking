package user

import (
	"context"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepositoryCreateAndGetByID(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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

	suffix := strconv.FormatInt(time.Now().UnixNano(), 10)
	username := "test_" + suffix

	want := User{
		Username:     username,
		Email:        username + "@example.com",
		PasswordHash: "test-hash",
	}

	if err := repo.Create(ctx, &want); err != nil {
		t.Fatalf("create user: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := pool.Exec(cleanupCtx, "DELETE FROM users WHERE email = $1", want.Email)
		if err != nil {
			t.Errorf("delete test user: %v", err)
		}
	})

	if want.ID <= 0 {
		t.Fatalf("expected a positive user ID, got %d", want.ID)
	}
	if want.CreatedAt.IsZero() {
		t.Fatal("expected PostgreSQL to set created_at")
	}

	if want.Role != "user" {
		t.Errorf("expected default role user, got %q", want.Role)
	}

	got, err := repo.GetByID(ctx, want.ID)
	if err != nil {
		t.Fatalf("get user by ID: %v", err)
	}
	if got == nil {
		t.Fatal("expected a user, got nil")
	}

	if got.ID != want.ID || got.Username != want.Username || got.Email != want.Email {
		t.Errorf("got ID=%d username=%q email=%q, want ID=%d username=%q email=%q",
			got.ID, got.Username, got.Email, want.ID, want.Username, want.Email)
	}
	if got.PasswordHash != want.PasswordHash {
		t.Error("password hash differs from the stored value")
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("got created_at %v, want %v", got.CreatedAt, want.CreatedAt)
	}

	if got.Role != want.Role {
		t.Errorf("expected role %q, got %q", want.Role, got.Role)
	}

	got, err = repo.GetByEmail(ctx, want.Email)

	if err != nil {
		t.Fatalf("get user by email: %v", err)
	}
	if got == nil {
		t.Fatal("expected a user, got nil")
	}

	if got.ID != want.ID || got.Username != want.Username || got.Email != want.Email {
		t.Errorf("got ID=%d username=%q email=%q, want ID=%d username=%q email=%q",
			got.ID, got.Username, got.Email, want.ID, want.Username, want.Email)
	}
	if got.PasswordHash != want.PasswordHash {
		t.Error("password hash differs from the stored value")
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("got created_at %v, want %v", got.CreatedAt, want.CreatedAt)
	}

	if got.Role != want.Role {
		t.Errorf("expected role %q, got %q", want.Role, got.Role)
	}

}

func TestRepositoryGetByIDNotFound(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
	got, err := repo.GetByID(ctx, -1)

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
	if got != nil {
		t.Errorf("expected nil user, got %+v", got)
	}
}

func TestRepositoryCreateDuplicate(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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

	suffix := strconv.FormatInt(time.Now().UnixNano(), 10)
	username := "test_" + suffix
	otherUsername := username + "_other"
	email := username + "@example.com"
	otherEmail := otherUsername + "@example.com"

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := pool.Exec(
			cleanupCtx,
			"DELETE FROM users WHERE email IN ($1, $2)",
			email,
			otherEmail,
		)
		if err != nil {
			t.Errorf("delete test users: %v", err)
		}
	})

	firstUser := User{
		Username:     username,
		Email:        email,
		PasswordHash: "test-hash",
	}
	if err := repo.Create(ctx, &firstUser); err != nil {
		t.Fatalf("create first user: %v", err)
	}

	t.Run("duplicate username", func(t *testing.T) {
		u := User{
			Username:     username,
			Email:        otherEmail,
			PasswordHash: "test-hash",
		}

		err := repo.Create(ctx, &u)
		if !errors.Is(err, ErrUserAlreadyExists) {
			t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
		}
	})

	t.Run("duplicate email", func(t *testing.T) {
		u := User{
			Username:     otherUsername,
			Email:        email,
			PasswordHash: "test-hash",
		}

		err := repo.Create(ctx, &u)
		if !errors.Is(err, ErrUserAlreadyExists) {
			t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
		}
	})
}
