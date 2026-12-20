package investmenttransaction

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type ListInvestmentTransactionsUseCase struct {
	lister usecases.InvestmentTransactionLister
	logger *zap.Logger
}

func NewListInvestmentTransactionsUseCase(lister usecases.InvestmentTransactionLister, logger *zap.Logger) ListInvestmentTransactionsUseCase {
	return ListInvestmentTransactionsUseCase{lister, logger}
}

func (u *ListInvestmentTransactionsUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id, investmentId domain.Id) ([]dtos.InvestmentTransactionDto, error) {
	result, err := u.lister.List(ctx, userId, accountId, investmentId)
	if err != nil {
		return []dtos.InvestmentTransactionDto{}, err
	}
	listDtos := make([]dtos.InvestmentTransactionDto, 0, len(result))
	for _, tx := range result {
		listDtos = append(listDtos, dtos.NewInvestmentTransactionDto(tx))
	}
	return listDtos, nil
}
