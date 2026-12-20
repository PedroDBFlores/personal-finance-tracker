package account

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type CreateAccountUseCase struct {
	creator usecases.AccountCreator
	logger  *zap.Logger
}

func NewCreateAccountUseCase(creator usecases.AccountCreator, logger *zap.Logger) CreateAccountUseCase {
	return CreateAccountUseCase{creator, logger}
}

func (u *CreateAccountUseCase) Execute(ctx context.Context, userId domain.Id, dto dtos.CreateAccountDto) (*domain.Id, error) {
	account, err := domain.NewAccount(0, userId, dto.Name, dto.Type, dto.Currency, dto.CreatedAt)
	if err != nil {
		return nil, err
	}
	u.logger.Debug("calling account creator", zap.Any("account", account))
	return u.creator.Create(ctx, account)
}
