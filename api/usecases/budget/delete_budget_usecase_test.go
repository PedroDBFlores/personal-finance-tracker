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

func TestDeleteBudgetUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.Id(1)
	accountId := domain.NewId()
	budgetId := domain.NewId()

	t.Run("deletes a budget", func(t *testing.T) {
		deleter := usecasesfakes.FakeBudgetDeleter{}
		deleter.DeleteReturns(nil)
		useCase := budget.NewDeleteBudgetUseCase(&deleter, logger)

		err := useCase.Execute(ctx, userId, accountId, budgetId)
		require.NoError(t, err)

		ctxArg, calledUserId, calledAccountId, calledId := deleter.DeleteArgsForCall(0)
		require.Equal(t, ctx, ctxArg)
		require.Equal(t, userId, calledUserId)
		require.Equal(t, accountId, calledAccountId)
		require.Equal(t, budgetId, calledId)
	})

	t.Run("propagates deleter errors", func(t *testing.T) {
		deleter := usecasesfakes.FakeBudgetDeleter{}
		deleter.DeleteReturns(app_errors.NewResourceNotFoundError("Budget", budgetId.String()))
		useCase := budget.NewDeleteBudgetUseCase(&deleter, logger)

		err := useCase.Execute(ctx, userId, accountId, budgetId)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Budget", budgetId.String()))
	})
}
