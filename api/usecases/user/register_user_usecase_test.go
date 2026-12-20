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

func TestRegisterUserUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	dto := dtos.NewRegisterUserDto("pedro@example.com", "secret-password")

	t.Run("registers a user with a hashed password", func(t *testing.T) {
		creator := &usecasesfakes.FakeUserCreator{}
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		getter.GetByEmailReturns(nil, app_errors.NewResourceNotFoundError("User", dto.Email))
		randomId := domain.Id(42)
		creator.CreateReturns(&randomId, nil)
		useCase := user.NewRegisterUserUseCase(creator, getter, logger)

		id, err := useCase.Execute(ctx, dto)
		require.NoError(t, err)
		require.Equal(t, &randomId, id)

		require.Equal(t, 1, getter.GetByEmailCallCount())
		_, emailArg := getter.GetByEmailArgsForCall(0)
		require.Equal(t, dto.Email, emailArg)

		require.Equal(t, 1, creator.CreateCallCount())
		_, createdUser := creator.CreateArgsForCall(0)
		require.Equal(t, dto.Email, createdUser.Email)
		require.NotEqual(t, dto.Password, createdUser.PasswordHash)
		require.NoError(t, bcrypt.CompareHashAndPassword([]byte(createdUser.PasswordHash), []byte(dto.Password)))
		require.WithinDuration(t, time.Now(), createdUser.CreatedAt, 5*time.Second)
	})

	t.Run("returns an error when the email is already registered", func(t *testing.T) {
		creator := &usecasesfakes.FakeUserCreator{}
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		existing := domain.User{Id: 1, Email: dto.Email, PasswordHash: "hash", CreatedAt: time.Now()}
		getter.GetByEmailReturns(&existing, nil)
		useCase := user.NewRegisterUserUseCase(creator, getter, logger)

		_, err := useCase.Execute(ctx, dto)
		require.ErrorAs(t, err, &app_errors.EmailAlreadyRegisteredError{})
		require.Equal(t, 0, creator.CreateCallCount())
	})

	t.Run("returns a validation error when the password is empty", func(t *testing.T) {
		creator := &usecasesfakes.FakeUserCreator{}
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		useCase := user.NewRegisterUserUseCase(creator, getter, logger)

		_, err := useCase.Execute(ctx, dtos.NewRegisterUserDto(dto.Email, ""))
		require.ErrorAs(t, err, &domain.ValidationError{})
		require.Equal(t, 0, creator.CreateCallCount())
	})

	t.Run("returns a validation error when the email is malformed", func(t *testing.T) {
		creator := &usecasesfakes.FakeUserCreator{}
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		getter.GetByEmailReturns(nil, app_errors.NewResourceNotFoundError("User", "nope"))
		useCase := user.NewRegisterUserUseCase(creator, getter, logger)

		_, err := useCase.Execute(ctx, dtos.NewRegisterUserDto("not-an-email", "secret"))
		require.ErrorAs(t, err, &domain.ValidationError{})
		require.Equal(t, 0, creator.CreateCallCount())
	})

	t.Run("propagates the creator error", func(t *testing.T) {
		creator := &usecasesfakes.FakeUserCreator{}
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		getter.GetByEmailReturns(nil, app_errors.NewResourceNotFoundError("User", dto.Email))
		creator.CreateReturns(nil, app_errors.NewResourceNotFoundError("User", "1"))
		useCase := user.NewRegisterUserUseCase(creator, getter, logger)

		_, err := useCase.Execute(ctx, dto)
		require.Error(t, err)
	})
}
