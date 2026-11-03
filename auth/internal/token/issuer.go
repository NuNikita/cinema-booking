package token

import (
	"crypto/rsa"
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

func (m *Manager) Generate(userID int64) (string, error) {
	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		Issuer:    "cinema-auth",
		Audience:  jwt.ClaimStrings{"cinema-api"},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	signed, err := token.SignedString(m.privateKey)

	if err != nil {
		return "", fmt.Errorf("generate jwt: %w", err)
	}

	return signed, nil


}
