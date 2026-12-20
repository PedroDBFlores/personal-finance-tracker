package budget

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type CreateBudgetUseCase struct {
	creator usecases.BudgetCreator
	logger  *zap.Logger
}

func NewCreateBudgetUseCase(creator usecases.BudgetCreator, logger *zap.Logger) CreateBudgetUseCase {
	return CreateBudgetUseCase{creator, logger}
}

func (u *CreateBudgetUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id, dto dtos.CreateBudgetDto) (*domain.Id, error) {
	ym, err := domain.NewYearMonth(dto.Year, dto.Month)
	if err != nil {
		return nil, err
	}
	b, err := domain.NewBudget(accountId, dto.Category, ym, dto.Amount)
	if err != nil {
		return nil, err
	}
	u.logger.Debug("calling budget creator", zap.Any("budget", b))
	return u.creator.Create(ctx, userId, accountId, b)
}
