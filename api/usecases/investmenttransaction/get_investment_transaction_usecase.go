package investmenttransaction

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type GetInvestmentTransactionUseCase struct {
	getter usecases.InvestmentTransactionGetter
	logger *zap.Logger
}

func NewGetInvestmentTransactionUseCase(getter usecases.InvestmentTransactionGetter, logger *zap.Logger) GetInvestmentTransactionUseCase {
	return GetInvestmentTransactionUseCase{getter, logger}
}

func (u *GetInvestmentTransactionUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id, investmentId, id domain.Id) (*dtos.InvestmentTransactionDto, error) {
	result, err := u.getter.Get(ctx, userId, accountId, investmentId, id)
	if err != nil {
		return nil, err
	}
	dto := dtos.NewInvestmentTransactionDto(*result)
	return &dto, nil
}
