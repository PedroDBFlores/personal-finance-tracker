package account

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type UpdateAccountUseCase struct {
	updater usecases.AccountUpdater
	logger  *zap.Logger
}

func NewUpdateAccountUseCase(updater usecases.AccountUpdater, logger *zap.Logger) UpdateAccountUseCase {
	return UpdateAccountUseCase{updater, logger}
}

func (u *UpdateAccountUseCase) Execute(ctx context.Context, userId, id domain.Id, update domain.AccountPatch) error {
	u.logger.Debug("updating account", zap.Any("id", id), zap.Any("update", update))
	return u.updater.Update(ctx, userId, id, update)
}
