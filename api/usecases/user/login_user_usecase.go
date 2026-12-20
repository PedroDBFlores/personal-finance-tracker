package user

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type LoginUserUseCase struct {
	getter usecases.UserByEmailGetter
	logger *zap.Logger
}

func NewLoginUserUseCase(getter usecases.UserByEmailGetter, logger *zap.Logger) LoginUserUseCase {
	return LoginUserUseCase{getter, logger}
}

func (u *LoginUserUseCase) Execute(ctx context.Context, dto dtos.LoginUserDto) (*domain.User, error) {
	u.logger.Debug("looking up user by email", zap.String("email", dto.Email))
	found, err := u.getter.GetByEmail(ctx, dto.Email)
	if err != nil {
		if _, notFound := errors.AsType[app_errors.ResourceNotFoundError](err); notFound {
			return nil, app_errors.NewInvalidCredentialsError()
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(found.PasswordHash), []byte(dto.Password)); err != nil {
		return nil, app_errors.NewInvalidCredentialsError()
	}
	return found, nil
}
