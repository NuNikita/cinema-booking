package token

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
)

type Verifier struct {
	publicKey *rsa.PublicKey
}

type Identity struct {
	ID   int64
	Role string
}

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func NewVerifier(publicKey *rsa.PublicKey) *Verifier {
	return &Verifier{publicKey: publicKey}
}

func (v *Verifier) Verify(rawToken string) (Identity, error) {
	claims := &Claims{}

	parsed, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		func(_ *jwt.Token) (any, error) {
			return v.publicKey, nil
		},
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer("cinema-auth"),
		jwt.WithAudience("cinema-api"),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil {
		return Identity{}, fmt.Errorf("verify token: %w", err)
	}
	if !parsed.Valid {
		return Identity{}, errors.New("invalid token")
	}

	id, err := strconv.ParseInt(claims.Subject, 10, 64)

	role := claims.Role

	if err != nil {
		return Identity{}, fmt.Errorf("verify parse id: %w", err)
	}

	if id <= 0 {
		return Identity{}, errors.New("invalid user id")
	}

	if role != "user" && role != "admin" {
		return Identity{}, errors.New("invalid role")
	}

	return Identity{ID: id, Role: role}, nil
}
