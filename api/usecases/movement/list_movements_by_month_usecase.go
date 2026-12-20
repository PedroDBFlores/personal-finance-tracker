package movement

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type ListMovementsByMonthUseCase struct {
	accountGetter usecases.AccountGetter
	byMonthLister usecases.MovementByMonthLister
	logger        *zap.Logger
}

func NewListMovementsByMonthUseCase(accountGetter usecases.AccountGetter, byMonthLister usecases.MovementByMonthLister, logger *zap.Logger) ListMovementsByMonthUseCase {
	return ListMovementsByMonthUseCase{accountGetter, byMonthLister, logger}
}

func (u *ListMovementsByMonthUseCase) Execute(ctx context.Context, userId domain.Id, accountId domain.Id, year, month int) ([]dtos.MovementDto, error) {
	if _, err := u.accountGetter.Get(ctx, userId, accountId); err != nil {
		return nil, err
	}
	u.logger.Debug("listing movements by month", zap.Any("accountId", accountId), zap.Int("year", year), zap.Int("month", month))
	movements, err := u.byMonthLister.ListByMonth(ctx, userId, accountId, year, month)
	if err != nil {
		return nil, err
	}
	result := make([]dtos.MovementDto, 0, len(movements))
	for _, m := range movements {
		result = append(result, dtos.NewMovementDto(m))
	}
	return result, nil
}
