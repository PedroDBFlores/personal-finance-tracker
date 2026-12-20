package investment

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type ListInvestmentsUseCase struct {
	lister   usecases.InvestmentLister
	txLister usecases.InvestmentTransactionLister
	logger   *zap.Logger
}

func NewListInvestmentsUseCase(lister usecases.InvestmentLister, txLister usecases.InvestmentTransactionLister, logger *zap.Logger) ListInvestmentsUseCase {
	return ListInvestmentsUseCase{lister, txLister, logger}
}

func (u *ListInvestmentsUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id) ([]dtos.InvestmentDto, error) {
	investments, err := u.lister.List(ctx, userId, accountId)
	if err != nil {
		return []dtos.InvestmentDto{}, err
	}
	listInvestmentDtos := make([]dtos.InvestmentDto, 0, len(investments))
	for i := range investments {
		u.logger.Debug("listing transactions to calculate current value", zap.Any("investmentId", investments[i].Id))
		transactions, err := u.txLister.List(ctx, userId, accountId, investments[i].Id)
		if err != nil {
			return []dtos.InvestmentDto{}, err
		}
		investments[i].UpdateCurrentValue(transactions)
		listInvestmentDtos = append(listInvestmentDtos, dtos.NewInvestmentDto(investments[i]))
	}
	return listInvestmentDtos, nil
}
