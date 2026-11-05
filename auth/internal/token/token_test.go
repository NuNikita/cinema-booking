package token

import (
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndVerify(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}

	manager := NewManager(key, time.Minute)
	verifier := NewVerifier(&key.PublicKey)

	const wantID int64 = 42

	rawToken, err := manager.Generate(wantID, "user")
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	gotID, err := verifier.Verify(rawToken)
	if err != nil {
		t.Fatalf("verify token: %v", err)
	}

	if gotID != wantID {
		t.Fatalf("expected user ID %d, got %d", wantID, gotID)
	}
}

func TestVerifyExpiredToken(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}

	const userId int64 = 20

	manager := NewManager(key, -time.Second)
	verifier := NewVerifier(&key.PublicKey)

	tok, err := manager.Generate(userId, "user")

	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	_, err = verifier.Verify(tok)

	if !errors.Is(err, jwt.ErrTokenExpired) {
		t.Fatalf("expected expired token error, got %v", err)
	}

}

func TestVerifyWrongKey(t *testing.T) {
	signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate signing key: %v", err)
	}

	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate other key: %v", err)
	}

	manager := NewManager(signingKey, time.Minute)
	verifier := NewVerifier(&otherKey.PublicKey)

	rawToken, err := manager.Generate(42, "user")
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	_, err = verifier.Verify(rawToken)

	if !errors.Is(err, jwt.ErrTokenSignatureInvalid) {
		t.Fatalf("expected invalid signature error, got %v", err)
	}
}
