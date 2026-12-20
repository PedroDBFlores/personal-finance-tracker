package budget_test

import (
	"context"
	"go.uber.org/zap"
	"testing"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/budget"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/usecasesfakes"
	"github.com/stretchr/testify/require"
)

func TestUpdateBudgetUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.Id(1)
	accountId := domain.NewId()
	budgetId := domain.NewId()
	newAmount := domain.Money(50000)
	update := domain.BudgetPatch{Amount: &newAmount}

	t.Run("forwards the patch to the updater", func(t *testing.T) {
		updater := usecasesfakes.FakeBudgetUpdater{}
		updater.UpdateReturns(nil)
		useCase := budget.NewUpdateBudgetUseCase(&updater, logger)

		err := useCase.Execute(ctx, userId, accountId, budgetId, update)
		require.NoError(t, err)

		ctxArg, calledUserId, calledAccountId, calledId, patchArg := updater.UpdateArgsForCall(0)
		require.Equal(t, ctx, ctxArg)
		require.Equal(t, userId, calledUserId)
		require.Equal(t, accountId, calledAccountId)
		require.Equal(t, budgetId, calledId)
		require.Equal(t, update, patchArg)
	})

	t.Run("propagates updater errors", func(t *testing.T) {
		updater := usecasesfakes.FakeBudgetUpdater{}
		updater.UpdateReturns(app_errors.NewResourceNotFoundError("Budget", budgetId.String()))
		useCase := budget.NewUpdateBudgetUseCase(&updater, logger)

		err := useCase.Execute(ctx, userId, accountId, budgetId, update)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Budget", budgetId.String()))
	})
}
