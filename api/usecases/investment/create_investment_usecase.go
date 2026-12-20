package investment

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type CreateInvestmentUseCase struct {
	creator usecases.InvestmentCreator
	logger  *zap.Logger
}

func NewCreateInvestmentUseCase(creator usecases.InvestmentCreator, logger *zap.Logger) CreateInvestmentUseCase {
	return CreateInvestmentUseCase{creator, logger}
}

func (u *CreateInvestmentUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id, dto dtos.CreateInvestmentDto) (*domain.Id, error) {
	investment, err := domain.NewInvestment(0, accountId, dto.Name, dto.Type, dto.Currency, dto.PurchaseDate, dto.MaturityDate)
	if err != nil {
		return nil, err
	}
	u.logger.Debug("calling investment creator", zap.Any("investment", investment))
	return u.creator.Create(ctx, userId, accountId, investment)
}
