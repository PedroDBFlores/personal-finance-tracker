package main

import (
	"context"
	"errors"
	"os"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/pedrodbflores/personal-finance-tracker/adapters/database"
	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
)

// migrateLegacyAccounts attaches pre-auth accounts (user_id = 0, i.e. created
// before multi-user support) to a legacy user so existing local data keeps
// working. The legacy user's credentials come from LEGACY_USER_EMAIL /
// LEGACY_USER_PASSWORD (defaults shown in the warning log).
func migrateLegacyAccounts(db *gorm.DB, userRepo database.UserRepository, logger *zap.Logger) {
	ctx := context.Background()
	var orphaned int64
	if err := db.Model(&database.Account{}).Where("user_id = 0").Count(&orphaned).Error; err != nil {
		logger.Error("failed to count legacy accounts", zap.Error(err))
		return
	}
	if orphaned == 0 {
		return
	}
	email := envOr("LEGACY_USER_EMAIL", "legacy@example.com")
	password := envOr("LEGACY_USER_PASSWORD", "legacy-password")

	user, err := userRepo.GetByEmail(ctx, email)
	if err != nil {
		if _, notFound := errors.AsType[app_errors.ResourceNotFoundError](err); !notFound {
			logger.Error("failed to look up the legacy user", zap.Error(err))
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			logger.Error("failed to hash the legacy user password", zap.Error(err))
			return
		}
		newUser, err := domain.NewUser(0, email, string(hash), time.Now())
		if err != nil {
			logger.Error("failed to build the legacy user", zap.Error(err))
			return
		}
		id, err := userRepo.Create(ctx, newUser)
		if err != nil {
			logger.Error("failed to create the legacy user", zap.Error(err))
			return
		}
		created, err := userRepo.GetByEmail(ctx, email)
		if err != nil {
			logger.Error("failed to reload the legacy user", zap.Error(err))
			return
		}
		user = created
		logger.Info("created the legacy user", zap.String("id", id.String()))
	}

	if err := db.Model(&database.Account{}).Where("user_id = 0").Update("user_id", uint(user.Id)).Error; err != nil {
		logger.Error("failed to attach legacy accounts", zap.Error(err))
		return
	}
	logger.Warn("attached pre-auth accounts to the legacy user; log in with these credentials to see them",
		zap.Int64("accounts", orphaned),
		zap.String("email", email),
		zap.String("password", password),
	)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
