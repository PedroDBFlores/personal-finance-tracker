package account

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type GetAccountUseCase struct {
	getter usecases.AccountGetter
	logger *zap.Logger
}

func NewGetAccountUseCase(getter usecases.AccountGetter, logger *zap.Logger) GetAccountUseCase {
	return GetAccountUseCase{getter, logger}
}

func (u *GetAccountUseCase) Execute(ctx context.Context, userId, id domain.Id) (*dtos.AccountDto, error) {
	result, err := u.getter.Get(ctx, userId, id)
	if err != nil {
		return nil, err
	}
	dto := dtos.NewAccountDto(*result)
	return &dto, nil
}
