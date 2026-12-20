package investmenttransaction_test

import (
	"context"
	"go.uber.org/zap"
	"testing"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/investmenttransaction"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/usecasesfakes"
	"github.com/stretchr/testify/require"
)

func TestUpdateInvestmentTransactionUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.Id(1)
	accountId := domain.Id(7)
	investmentId := domain.NewId()
	txId := domain.NewId()
	description := "Updated description"
	patch := domain.InvestmentTransactionPatch{Description: &description}

	t.Run("updates a transaction successfully", func(t *testing.T) {
		updater := usecasesfakes.FakeInvestmentTransactionUpdater{}
		updater.UpdateReturns(nil)
		useCase := investmenttransaction.NewUpdateInvestmentTransactionUseCase(&updater, logger)

		err := useCase.Execute(ctx, userId, accountId, investmentId, txId, patch)
		require.NoError(t, err)

		ctxArg, calledUserId, calledAccountId, calledInvestmentId, calledId, calledPatch := updater.UpdateArgsForCall(0)
		require.Equal(t, ctx, ctxArg)
		require.Equal(t, userId, calledUserId)
		require.Equal(t, accountId, calledAccountId)
		require.Equal(t, investmentId, calledInvestmentId)
		require.Equal(t, txId, calledId)
		require.Equal(t, patch, calledPatch)
	})

	t.Run("returns an error if the transaction doesn't exist", func(t *testing.T) {
		updater := usecasesfakes.FakeInvestmentTransactionUpdater{}
		updater.UpdateReturns(app_errors.NewResourceNotFoundError("InvestmentTransaction", txId.String()))
		useCase := investmenttransaction.NewUpdateInvestmentTransactionUseCase(&updater, logger)

		err := useCase.Execute(ctx, userId, accountId, investmentId, txId, patch)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("InvestmentTransaction", txId.String()))
	})
}
