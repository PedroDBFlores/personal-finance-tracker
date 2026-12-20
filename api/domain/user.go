package domain

import (
	"strings"
	"time"
)

// User represents an authenticated user of the tracker. All financial data
// (accounts, movements, investments, budgets) is owned by a user.
type User struct {
	// Id represents the unique user identifier.
	Id Id
	// Email is the user's login email, unique across users.
	Email string
	// PasswordHash is the bcrypt hash of the user's password, never the plain password.
	PasswordHash string
	// CreatedAt defines when the user was registered.
	CreatedAt time.Time
}

// NewUser creates a new User based on the provided parameters.
// It returns a ValidationError if the email is empty or malformed, or the
// password hash is empty.
func NewUser(id Id, email, passwordHash string, createdAt time.Time) (User, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return User{}, newValidationError("user email is required")
	}
	if !strings.Contains(email, "@") {
		return User{}, newValidationError("invalid user email %q", email)
	}
	if passwordHash == "" {
		return User{}, newValidationError("user password hash is required")
	}
	return User{
		Id:           id,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    createdAt,
	}, nil
}
