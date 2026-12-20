package budget

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type GetBudgetUseCase struct {
	getter usecases.BudgetGetter
	logger *zap.Logger
}

func NewGetBudgetUseCase(getter usecases.BudgetGetter, logger *zap.Logger) GetBudgetUseCase {
	return GetBudgetUseCase{getter, logger}
}

func (u *GetBudgetUseCase) Execute(ctx context.Context, userId domain.Id, accountId, id domain.Id) (*dtos.BudgetDto, error) {
	result, err := u.getter.Get(ctx, userId, accountId, id)
	if err != nil {
		return nil, err
	}
	dto := dtos.NewBudgetDto(*result)
	return &dto, nil
}
