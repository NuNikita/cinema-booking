package token

import (
	"context"
	"net/http"
	"strings"
)

type contextIdentity int

var identity contextIdentity = 0

func IdentityFromContext(ctx context.Context) (Identity, bool) {
	val, ok := ctx.Value(identity).(Identity)
	return val, ok
}

func (v *Verifier) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		parts := strings.Fields(header)

		if len(parts) != 2 || !strings.EqualFold("Bearer", parts[0]) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "invalid jwt token", http.StatusUnauthorized)
			return
		}

		token := parts[1]

		iden, err := v.Verify(token)

		if err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if iden.Role != "admin" {
			http.Error(w, "u dont have permission", http.StatusForbidden)
			return
		}

		ctx := context.WithValue(r.Context(), identity, iden)

		next(w, r.WithContext(ctx))

	}
}
