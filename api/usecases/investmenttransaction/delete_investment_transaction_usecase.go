package investmenttransaction

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type DeleteInvestmentTransactionUseCase struct {
	deleter usecases.InvestmentTransactionDeleter
	logger  *zap.Logger
}

func NewDeleteInvestmentTransactionUseCase(deleter usecases.InvestmentTransactionDeleter, logger *zap.Logger) DeleteInvestmentTransactionUseCase {
	return DeleteInvestmentTransactionUseCase{deleter, logger}
}

func (u *DeleteInvestmentTransactionUseCase) Execute(ctx context.Context, accountId domain.Id, investmentId, id domain.Id) error {
	u.logger.Debug("deleting investment transaction", zap.Any("accountId", accountId), zap.Any("investmentId", investmentId), zap.Any("id", id))
	return u.deleter.Delete(ctx, accountId, investmentId, id)
}
