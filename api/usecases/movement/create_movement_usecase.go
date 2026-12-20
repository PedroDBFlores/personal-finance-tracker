package movement

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type CreateMovementUseCase struct {
	creator usecases.MovementCreator
	logger  *zap.Logger
}

func NewCreateMovementUseCase(creator usecases.MovementCreator, logger *zap.Logger) CreateMovementUseCase {
	return CreateMovementUseCase{creator, logger}
}

func (u *CreateMovementUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id, dto dtos.CreateMovementDto) (*domain.Id, error) {
	movement, err := domain.NewMovement(accountId, dto.Description, dto.Value, dto.Type, dto.Date, dto.Category)
	if err != nil {
		return nil, err
	}
	u.logger.Debug("calling movement creator", zap.Any("movement", movement))
	return u.creator.Create(ctx, userId, accountId, movement)
}
