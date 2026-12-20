package user

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type RegisterUserUseCase struct {
	creator usecases.UserCreator
	getter  usecases.UserByEmailGetter
	logger  *zap.Logger
}

func NewRegisterUserUseCase(creator usecases.UserCreator, getter usecases.UserByEmailGetter, logger *zap.Logger) RegisterUserUseCase {
	return RegisterUserUseCase{creator, getter, logger}
}

func (u *RegisterUserUseCase) Execute(ctx context.Context, dto dtos.RegisterUserDto) (*domain.Id, error) {
	if dto.Password == "" {
		return nil, domain.ValidationError{Msg: "user password is required"}
	}
	u.logger.Debug("checking whether the email is already registered", zap.String("email", dto.Email))
	if _, err := u.getter.GetByEmail(ctx, dto.Email); err == nil {
		return nil, app_errors.NewEmailAlreadyRegisteredError(dto.Email)
	} else if _, notFound := errors.AsType[app_errors.ResourceNotFoundError](err); !notFound {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	newUser, err := domain.NewUser(0, dto.Email, string(hash), time.Now())
	if err != nil {
		return nil, err
	}
	u.logger.Debug("calling user creator", zap.String("email", newUser.Email))
	return u.creator.Create(ctx, newUser)
}
