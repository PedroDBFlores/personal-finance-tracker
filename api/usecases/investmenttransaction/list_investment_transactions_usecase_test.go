package investmenttransaction_test

import (
	"context"
	"go.uber.org/zap"
	"testing"
	"time"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/investmenttransaction"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/usecasesfakes"
	"github.com/stretchr/testify/require"
)

func TestListInvestmentTransactionsUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.Id(1)
	accountId := domain.Id(7)
	investmentId := domain.NewId()

	t.Run("lists transactions of an investment", func(t *testing.T) {
		lister := usecasesfakes.FakeInvestmentTransactionLister{}
		tx, err := domain.NewInvestmentTransaction(domain.NewId(), investmentId, domain.Buy, 0, domain.Money(1000), domain.Money(10000), time.Now(), "Buy")
		require.NoError(t, err)
		lister.ListReturns([]domain.InvestmentTransaction{tx}, nil)
		useCase := investmenttransaction.NewListInvestmentTransactionsUseCase(&lister, logger)

		dtos, err := useCase.Execute(ctx, userId, accountId, investmentId)
		require.NoError(t, err)
		require.Len(t, dtos, 1)
		require.Equal(t, domain.Buy, dtos[0].Type)

		ctxArg, calledUserId, calledAccountId, calledInvestmentId := lister.ListArgsForCall(0)
		require.Equal(t, ctx, ctxArg)
		require.Equal(t, userId, calledUserId)
		require.Equal(t, accountId, calledAccountId)
		require.Equal(t, investmentId, calledInvestmentId)
	})

	t.Run("returns an error if listing fails", func(t *testing.T) {
		lister := usecasesfakes.FakeInvestmentTransactionLister{}
		lister.ListReturns(nil, app_errors.NewResourceNotFoundError("InvestmentTransaction", "1"))
		useCase := investmenttransaction.NewListInvestmentTransactionsUseCase(&lister, logger)

		dtos, err := useCase.Execute(ctx, userId, accountId, investmentId)
		require.Error(t, err)
		require.Empty(t, dtos)
	})
}
