package investment

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type GetInvestmentUseCase struct {
	getter   usecases.InvestmentGetter
	txLister usecases.InvestmentTransactionLister
	logger   *zap.Logger
}

func NewGetInvestmentUseCase(getter usecases.InvestmentGetter, txLister usecases.InvestmentTransactionLister, logger *zap.Logger) GetInvestmentUseCase {
	return GetInvestmentUseCase{getter, txLister, logger}
}

func (u *GetInvestmentUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id, id domain.Id) (*dtos.InvestmentDto, error) {
	investment, err := u.getter.Get(ctx, userId, accountId, id)
	if err != nil {
		return nil, err
	}
	u.logger.Debug("listing transactions to calculate current value", zap.Any("investmentId", id))
	transactions, err := u.txLister.List(ctx, userId, accountId, id)
	if err != nil {
		return nil, err
	}
	investment.UpdateCurrentValue(transactions)
	dto := dtos.NewInvestmentDto(*investment)
	return &dto, nil
}
