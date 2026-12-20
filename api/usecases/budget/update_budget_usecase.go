package budget

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type UpdateBudgetUseCase struct {
	updater usecases.BudgetUpdater
	logger  *zap.Logger
}

func NewUpdateBudgetUseCase(updater usecases.BudgetUpdater, logger *zap.Logger) UpdateBudgetUseCase {
	return UpdateBudgetUseCase{updater, logger}
}

func (u *UpdateBudgetUseCase) Execute(ctx context.Context, userId domain.Id, accountId, id domain.Id, update domain.BudgetPatch) error {
	u.logger.Debug("updating budget", zap.Any("accountId", accountId), zap.Any("id", id), zap.Any("update", update))
	return u.updater.Update(ctx, userId, accountId, id, update)
}
