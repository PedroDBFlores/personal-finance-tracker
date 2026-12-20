package account

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type DeleteAccountUseCase struct {
	deleter usecases.AccountDeleter
	logger  *zap.Logger
}

func NewDeleteAccountUseCase(deleter usecases.AccountDeleter, logger *zap.Logger) DeleteAccountUseCase {
	return DeleteAccountUseCase{deleter, logger}
}

func (u *DeleteAccountUseCase) Execute(ctx context.Context, userId, id domain.Id) error {
	u.logger.Debug("calling account deleter", zap.Any("id", id))
	return u.deleter.Delete(ctx, userId, id)
}
