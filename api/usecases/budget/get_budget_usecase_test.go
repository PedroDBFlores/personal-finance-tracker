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

func TestGetBudgetUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.Id(1)
	accountId := domain.NewId()

	t.Run("gets a budget by id", func(t *testing.T) {
		getter := usecasesfakes.FakeBudgetGetter{}
		b, err := domain.NewBudget(accountId, "Groceries", domain.YearMonth{Year: 2025, Month: 3}, domain.Money(40000))
		require.NoError(t, err)
		b.Id = domain.NewId()
		getter.GetReturns(&b, nil)
		useCase := budget.NewGetBudgetUseCase(&getter, logger)

		result, err := useCase.Execute(ctx, userId, accountId, b.Id)
		require.NoError(t, err)
		require.Equal(t, dtos.NewBudgetDto(b), *result)

		ctxArg, calledUserId, calledAccountId, calledId := getter.GetArgsForCall(0)
		require.Equal(t, ctx, ctxArg)
		require.Equal(t, userId, calledUserId)
		require.Equal(t, accountId, calledAccountId)
		require.Equal(t, b.Id, calledId)
	})

	t.Run("returns an error if getting the budget fails", func(t *testing.T) {
		getter := usecasesfakes.FakeBudgetGetter{}
		getter.GetReturns(nil, app_errors.NewResourceNotFoundError("Budget", "123"))
		useCase := budget.NewGetBudgetUseCase(&getter, logger)

		result, err := useCase.Execute(ctx, userId, accountId, domain.NewId())
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Budget", "123"))
		require.Nil(t, result)
	})
}
