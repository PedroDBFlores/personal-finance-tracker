package investmenttransaction

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type CreateInvestmentTransactionUseCase struct {
	creator usecases.InvestmentTransactionCreator
	logger  *zap.Logger
}

func NewCreateInvestmentTransactionUseCase(creator usecases.InvestmentTransactionCreator, logger *zap.Logger) CreateInvestmentTransactionUseCase {
	return CreateInvestmentTransactionUseCase{creator, logger}
}

func (u *CreateInvestmentTransactionUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id, investmentId domain.Id, dto dtos.CreateInvestmentTransactionDto) (*domain.Id, error) {
	tx, err := domain.NewInvestmentTransaction(0, investmentId, dto.Type, dto.Amount, dto.Quantity, dto.Price, dto.Date, dto.Description)
	if err != nil {
		return nil, err
	}
	u.logger.Debug("calling investment transaction creator", zap.Any("accountId", accountId), zap.Any("transaction", tx))
	return u.creator.Create(ctx, userId, accountId, investmentId, tx)
}
