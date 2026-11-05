package token

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Manager struct {
	privateKey *rsa.PrivateKey
	ttl        time.Duration
}

func NewManager(privateKey *rsa.PrivateKey, ttl time.Duration) *Manager {
	return &Manager{
		privateKey: privateKey,
		ttl:        ttl,
	}
}

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func (m *Manager) Generate(userID int64, role string) (string, error) {

	if userID < 1 || !(role == "admin" || role == "user") {
		return "", errors.New("issuer: bad arguments")
	}

	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		Issuer:    "cinema-auth",
		Audience:  jwt.ClaimStrings{"cinema-api"},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
	}

	cl := Claims{
		Role:             role,
		RegisteredClaims: claims,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, cl)

	signed, err := token.SignedString(m.privateKey)

	if err != nil {
		return "", fmt.Errorf("generate jwt: %w", err)
	}

	return signed, nil

}
