package user

import (
	"strings"
	"testing"
)

func TestValidateRegisterInput(t *testing.T) {
	tests := []struct {
		name     string
		username string
		email    string
		password string
		wantErr  bool
	}{
		{"valid registration", "nikita", "nikita@example.com", "pass1234", false},
		{"empty username", "", "nikita@example.com", "pass1234", true},
		{"blank username", "   ", "nikita@example.com", "pass1234", true},
		{"username with at sign", "nikita@home", "nikita@example.com", "pass1234", true},
		{"invalid email", "nikita", "not-an-email", "pass1234", true},
		{"email with display name", "nikita", "Nikita <nikita@example.com>", "pass1234", true},
		{"three characters rejected", "nikita", "nikita@example.com", "ёжя", true},
		{"four characters accepted", "nikita", "nikita@example.com", "ёжяк", false},
		{"72 bytes accepted", "nikita", "nikita@example.com", strings.Repeat("я", 36), false},
		{"73 bytes rejected", "nikita", "nikita@example.com", strings.Repeat("я", 36) + "a", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := RegisterInput{
				Username: tt.username,
				Email:    tt.email,
				Password: tt.password,
			}

			err := validateRegisterInput(input)
			if tt.wantErr && err == nil {
				t.Fatal("expected a validation error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
