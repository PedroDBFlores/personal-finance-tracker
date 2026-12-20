package investmenttransaction

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type UpdateInvestmentTransactionUseCase struct {
	updater usecases.InvestmentTransactionUpdater
	logger  *zap.Logger
}

func NewUpdateInvestmentTransactionUseCase(updater usecases.InvestmentTransactionUpdater, logger *zap.Logger) UpdateInvestmentTransactionUseCase {
	return UpdateInvestmentTransactionUseCase{updater, logger}
}

func (u *UpdateInvestmentTransactionUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id, investmentId, id domain.Id, update domain.InvestmentTransactionPatch) error {
	u.logger.Debug("updating investment transaction", zap.Any("accountId", accountId), zap.Any("investmentId", investmentId), zap.Any("id", id), zap.Any("update", update))
	return u.updater.Update(ctx, userId, accountId, investmentId, id, update)
}
