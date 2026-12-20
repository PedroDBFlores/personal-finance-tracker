package budget_test

import (
	"context"
	"go.uber.org/zap"
	"testing"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/budget"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/usecasesfakes"
	"github.com/stretchr/testify/require"
)

func TestCreateBudgetUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.Id(1)
	accountId := domain.NewId()
	dto := dtos.NewCreateBudgetDto("Groceries", 2025, 3, domain.Money(40000))

	t.Run("creates a budget successfully", func(t *testing.T) {
		creator := usecasesfakes.FakeBudgetCreator{}
		randomId := domain.NewId()
		creator.CreateReturns(&randomId, nil)
		useCase := budget.NewCreateBudgetUseCase(&creator, logger)

		id, err := useCase.Execute(ctx, userId, accountId, dto)
		require.NoError(t, err)
		require.Equal(t, randomId, *id)

		ctxArg, calledUserId, calledAccountId, modelBudget := creator.CreateArgsForCall(0)
		require.Equal(t, ctx, ctxArg)
		require.Equal(t, userId, calledUserId)
		require.Equal(t, accountId, calledAccountId)
		require.Equal(t, domain.Budget{
			AccountId: accountId,
			Category:  dto.Category,
			Month:     domain.YearMonth{Year: dto.Year, Month: dto.Month},
			Amount:    dto.Amount,
		}, modelBudget)
	})

	t.Run("returns an error if the month is invalid", func(t *testing.T) {
		creator := usecasesfakes.FakeBudgetCreator{}
		useCase := budget.NewCreateBudgetUseCase(&creator, logger)

		id, err := useCase.Execute(ctx, userId, accountId, dtos.NewCreateBudgetDto("Groceries", 2025, 13, domain.Money(40000)))
		require.ErrorIs(t, err, domain.ErrInvalidMonth)
		require.Nil(t, id)
		require.Equal(t, 0, creator.CreateCallCount())
	})

	t.Run("returns an error if it fails to create a budget", func(t *testing.T) {
		creator := usecasesfakes.FakeBudgetCreator{}
		creator.CreateReturns(nil, app_errors.NewResourceNotFoundError("Budget", "123"))
		useCase := budget.NewCreateBudgetUseCase(&creator, logger)

		id, err := useCase.Execute(ctx, userId, accountId, dto)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Budget", "123"))
		require.Nil(t, id)
	})
}
