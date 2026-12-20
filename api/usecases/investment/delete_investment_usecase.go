package investment

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type DeleteInvestmentUseCase struct {
	deleter usecases.InvestmentDeleter
	logger  *zap.Logger
}

func NewDeleteInvestmentUseCase(deleter usecases.InvestmentDeleter, logger *zap.Logger) DeleteInvestmentUseCase {
	return DeleteInvestmentUseCase{deleter, logger}
}

func (u *DeleteInvestmentUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id, id domain.Id) error {
	u.logger.Debug("deleting investment", zap.Any("accountId", accountId), zap.Any("id", id))
	return u.deleter.Delete(ctx, userId, accountId, id)
}
