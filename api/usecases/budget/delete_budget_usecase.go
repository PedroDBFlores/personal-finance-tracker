package budget

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type DeleteBudgetUseCase struct {
	deleter usecases.BudgetDeleter
	logger  *zap.Logger
}

func NewDeleteBudgetUseCase(deleter usecases.BudgetDeleter, logger *zap.Logger) DeleteBudgetUseCase {
	return DeleteBudgetUseCase{deleter, logger}
}

func (u *DeleteBudgetUseCase) Execute(ctx context.Context, userId domain.Id, accountId, id domain.Id) error {
	u.logger.Debug("deleting budget", zap.Any("accountId", accountId), zap.Any("id", id))
	return u.deleter.Delete(ctx, userId, accountId, id)
}
