package budget

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type ListBudgetsUseCase struct {
	lister usecases.BudgetLister
	logger *zap.Logger
}

func NewListBudgetsUseCase(lister usecases.BudgetLister, logger *zap.Logger) ListBudgetsUseCase {
	return ListBudgetsUseCase{lister, logger}
}

func (u *ListBudgetsUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id) ([]dtos.BudgetDto, error) {
	result, err := u.lister.List(ctx, userId, accountId)
	if err != nil {
		return []dtos.BudgetDto{}, err
	}
	budgetDtos := make([]dtos.BudgetDto, 0, len(result))
	for _, b := range result {
		budgetDtos = append(budgetDtos, dtos.NewBudgetDto(b))
	}
	return budgetDtos, nil
}
