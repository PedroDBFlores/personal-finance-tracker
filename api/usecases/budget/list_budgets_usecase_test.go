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

func TestListBudgetsUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.Id(1)
	accountId := domain.NewId()

	t.Run("lists the budgets of an account", func(t *testing.T) {
		lister := usecasesfakes.FakeBudgetLister{}
		b1, err := domain.NewBudget(accountId, "Groceries", domain.YearMonth{Year: 2025, Month: 3}, domain.Money(40000))
		require.NoError(t, err)
		b2, err := domain.NewBudget(accountId, "Rent", domain.YearMonth{Year: 2025, Month: 3}, domain.Money(100000))
		require.NoError(t, err)
		lister.ListReturns([]domain.Budget{b1, b2}, nil)
		useCase := budget.NewListBudgetsUseCase(&lister, logger)

		result, err := useCase.Execute(ctx, userId, accountId)
		require.NoError(t, err)
		require.Equal(t, []dtos.BudgetDto{dtos.NewBudgetDto(b1), dtos.NewBudgetDto(b2)}, result)

		ctxArg, calledUserId, calledAccountId := lister.ListArgsForCall(0)
		require.Equal(t, ctx, ctxArg)
		require.Equal(t, userId, calledUserId)
		require.Equal(t, accountId, calledAccountId)
	})

	t.Run("returns an error if listing fails", func(t *testing.T) {
		lister := usecasesfakes.FakeBudgetLister{}
		lister.ListReturns(nil, app_errors.NewResourceNotFoundError("Account", accountId.String()))
		useCase := budget.NewListBudgetsUseCase(&lister, logger)

		_, err := useCase.Execute(ctx, userId, accountId)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Account", accountId.String()))
	})
}
