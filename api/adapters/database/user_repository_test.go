package database_test

import (
	"context"
	"testing"
	"time"

	"github.com/pedrodbflores/personal-finance-tracker/adapters/database"
	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestUserRepository(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()

	t.Run("it creates a new user and gets it by email", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		repo := database.NewUserRepository(db)
		now := time.Now()
		user := domain.User{
			Email:        "pedro@example.com",
			PasswordHash: "hashed-password",
			CreatedAt:    now,
		}

		id, err := repo.Create(ctx, user)
		require.NoError(t, err)
		require.Greater(t, *id, uint(0))

		found, err := repo.GetByEmail(ctx, "pedro@example.com")
		require.NoError(t, err)
		require.NotNil(t, found)
		require.Equal(t, *id, found.Id)
		require.Equal(t, "pedro@example.com", found.Email)
		require.Equal(t, "hashed-password", found.PasswordHash)
		require.WithinDuration(t, now, found.CreatedAt, 0)
	})

	t.Run("it returns a not found error for an unknown email", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		repo := database.NewUserRepository(db)

		_, err = repo.GetByEmail(ctx, "ghost@example.com")
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})
	})

	t.Run("it rejects a duplicate email", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		repo := database.NewUserRepository(db)
		user := domain.User{Email: "pedro@example.com", PasswordHash: "hash", CreatedAt: time.Now()}

		_, err = repo.Create(ctx, user)
		require.NoError(t, err)
		_, err = repo.Create(ctx, user)
		require.Error(t, err)
	})
}
