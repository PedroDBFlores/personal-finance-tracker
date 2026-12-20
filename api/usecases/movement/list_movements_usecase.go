package movement

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type ListMovementsUseCase struct {
	lister usecases.MovementLister
	logger *zap.Logger
}

func NewListMovementsUseCase(lister usecases.MovementLister, logger *zap.Logger) ListMovementsUseCase {
	return ListMovementsUseCase{lister, logger}
}

func (u *ListMovementsUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id) ([]dtos.MovementDto, error) {
	result, err := u.lister.List(ctx, userId, accountId)
	if err != nil {
		return []dtos.MovementDto{}, err
	}
	var listMovementDtos []dtos.MovementDto
	for _, movement := range result {
		listMovementDtos = append(listMovementDtos, dtos.NewMovementDto(movement))
	}
	return listMovementDtos, nil
}
