package movement_test

import (
	"context"
	"go.uber.org/zap"
	"testing"
	"time"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/movement"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/usecasesfakes"
	"github.com/stretchr/testify/require"
)

func TestListMovementsUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.NewId()
	accountId := domain.NewId()

	t.Run("lists movements of an account", func(t *testing.T) {
		lister := usecasesfakes.FakeMovementLister{}
		movements := []domain.Movement{
			func() domain.Movement {
				m, err := domain.NewMovement(accountId, "Salary", domain.Money(100000), domain.MovementTypeCredit, time.Now(), "")
				require.NoError(t, err)
				m.Id = 1
				return m
			}(),
			func() domain.Movement {
				m, err := domain.NewMovement(accountId, "Groceries", domain.Money(2599), domain.MovementTypeDebit, time.Now(), "")
				require.NoError(t, err)
				m.Id = 2
				return m
			}(),
		}
		lister.ListReturns(movements, nil)
		useCase := movement.NewListMovementsUseCase(&lister, logger)

		result, err := useCase.Execute(ctx, userId, accountId)
		require.NoError(t, err)
		require.Len(t, result, 2)
		require.Equal(t, dtos.NewMovementDto(movements[0]), result[0])
		require.Equal(t, dtos.NewMovementDto(movements[1]), result[1])

		ctxArg, calledUserId, calledAccountId := lister.ListArgsForCall(0)
		require.Equal(t, ctx, ctxArg)
		require.Equal(t, userId, calledUserId)
		require.Equal(t, accountId, calledAccountId)
	})

	t.Run("returns an error if listing fails", func(t *testing.T) {
		lister := usecasesfakes.FakeMovementLister{}
		lister.ListReturns(nil, app_errors.NewResourceNotFoundError("Account", accountId.String()))
		useCase := movement.NewListMovementsUseCase(&lister, logger)

		result, err := useCase.Execute(ctx, userId, accountId)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Account", accountId.String()))
		require.Empty(t, result)
	})
}
