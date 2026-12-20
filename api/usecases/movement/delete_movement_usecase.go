package movement

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type DeleteMovementUseCase struct {
	deleter usecases.MovementDeleter
	logger  *zap.Logger
}

func NewDeleteMovementUseCase(deleter usecases.MovementDeleter, logger *zap.Logger) DeleteMovementUseCase {
	return DeleteMovementUseCase{deleter, logger}
}

func (u *DeleteMovementUseCase) Execute(ctx context.Context, userId domain.Id, accountId, id domain.Id) error {
	u.logger.Debug("deleting movement", zap.Any("accountId", accountId), zap.Any("id", id))
	return u.deleter.Delete(ctx, userId, accountId, id)
}
