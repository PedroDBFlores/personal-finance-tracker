package user_test

import (
	"context"
	"testing"
	"time"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/usecasesfakes"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/user"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func TestLoginUserUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	hash, err := bcrypt.GenerateFromPassword([]byte("secret-password"), bcrypt.DefaultCost)
	require.NoError(t, err)
	stored := domain.User{Id: 7, Email: "pedro@example.com", PasswordHash: string(hash), CreatedAt: time.Now()}

	t.Run("returns the user on valid credentials", func(t *testing.T) {
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		getter.GetByEmailReturns(&stored, nil)
		useCase := user.NewLoginUserUseCase(getter, logger)

		found, err := useCase.Execute(ctx, dtos.NewLoginUserDto(stored.Email, "secret-password"))
		require.NoError(t, err)
		require.Equal(t, &stored, found)

		_, emailArg := getter.GetByEmailArgsForCall(0)
		require.Equal(t, stored.Email, emailArg)
	})

	t.Run("returns invalid credentials on a wrong password", func(t *testing.T) {
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		getter.GetByEmailReturns(&stored, nil)
		useCase := user.NewLoginUserUseCase(getter, logger)

		_, err := useCase.Execute(ctx, dtos.NewLoginUserDto(stored.Email, "wrong-password"))
		require.ErrorAs(t, err, &app_errors.InvalidCredentialsError{})
	})

	t.Run("returns invalid credentials on an unknown email", func(t *testing.T) {
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		getter.GetByEmailReturns(nil, app_errors.NewResourceNotFoundError("User", "ghost@example.com"))
		useCase := user.NewLoginUserUseCase(getter, logger)

		_, err := useCase.Execute(ctx, dtos.NewLoginUserDto("ghost@example.com", "secret-password"))
		require.ErrorAs(t, err, &app_errors.InvalidCredentialsError{})
	})

	t.Run("propagates unexpected getter errors", func(t *testing.T) {
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		getter.GetByEmailReturns(nil, errBoom{})
		useCase := user.NewLoginUserUseCase(getter, logger)

		_, err := useCase.Execute(ctx, dtos.NewLoginUserDto(stored.Email, "secret-password"))
		require.ErrorAs(t, err, &errBoom{})
	})
}

type errBoom struct{}

func (errBoom) Error() string { return "boom" }
