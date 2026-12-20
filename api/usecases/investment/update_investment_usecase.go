package investment

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type UpdateInvestmentUseCase struct {
	updater usecases.InvestmentUpdater
	logger  *zap.Logger
}

func NewUpdateInvestmentUseCase(updater usecases.InvestmentUpdater, logger *zap.Logger) UpdateInvestmentUseCase {
	return UpdateInvestmentUseCase{updater, logger}
}

func (u *UpdateInvestmentUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id, id domain.Id, update domain.InvestmentPatch) error {
	u.logger.Debug("updating investment", zap.Any("accountId", accountId), zap.Any("id", id), zap.Any("update", update))
	return u.updater.Update(ctx, userId, accountId, id, update)
}
