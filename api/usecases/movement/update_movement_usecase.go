package movement

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type UpdateMovementUseCase struct {
	updater usecases.MovementUpdater
	logger  *zap.Logger
}

func NewUpdateMovementUseCase(updater usecases.MovementUpdater, logger *zap.Logger) UpdateMovementUseCase {
	return UpdateMovementUseCase{updater, logger}
}

func (u *UpdateMovementUseCase) Execute(ctx context.Context, userId domain.Id, accountId, id domain.Id, update domain.MovementPatch) error {
	u.logger.Debug("updating movement", zap.Any("accountId", accountId), zap.Any("id", id), zap.Any("update", update))
	return u.updater.Update(ctx, userId, accountId, id, update)
}
