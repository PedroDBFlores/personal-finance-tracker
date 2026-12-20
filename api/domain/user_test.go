package domain_test

import (
	"testing"
	"time"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/stretchr/testify/require"
)

func TestNewUser(t *testing.T) {
	now := time.Now()

	t.Run("creates a user with valid inputs", func(t *testing.T) {
		user, err := domain.NewUser(1, "pedro@example.com", "hashed-password", now)
		require.NoError(t, err)
		require.Equal(t, domain.Id(1), user.Id)
		require.Equal(t, "pedro@example.com", user.Email)
		require.Equal(t, "hashed-password", user.PasswordHash)
		require.Equal(t, now, user.CreatedAt)
	})

	t.Run("returns a validation error when the email is empty", func(t *testing.T) {
		_, err := domain.NewUser(1, "  ", "hashed-password", now)
		require.ErrorAs(t, err, &domain.ValidationError{})
	})

	t.Run("returns a validation error when the email is malformed", func(t *testing.T) {
		_, err := domain.NewUser(1, "not-an-email", "hashed-password", now)
		require.ErrorAs(t, err, &domain.ValidationError{})
	})

	t.Run("returns a validation error when the password hash is empty", func(t *testing.T) {
		_, err := domain.NewUser(1, "pedro@example.com", "", now)
		require.ErrorAs(t, err, &domain.ValidationError{})
	})
}
