package account_test

import (
	"context"
	"errors"
	"go.uber.org/zap"
	"testing"
	"time"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/account"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/usecasesfakes"
	"github.com/stretchr/testify/require"
)

func TestListAccountsUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.NewId()

	t.Run("returns a list of accounts", func(t *testing.T) {
		accountLister := usecasesfakes.FakeAccountLister{}
		bankA, err := domain.NewAccount(domain.NewId(), userId, "Bank A", domain.AccountTypeBank, domain.CurrencyEUR, time.Now())
		require.NoError(t, err)
		creditCardB, err := domain.NewAccount(domain.NewId(), userId, "Credit Card B", domain.AccountTypeCreditCard, domain.CurrencyEUR, time.Now())
		require.NoError(t, err)
		listAccounts := []domain.Account{bankA, creditCardB}
		var listAccountDtos []dtos.AccountDto
		for _, account := range listAccounts {
			listAccountDtos = append(listAccountDtos, dtos.NewAccountDto(account))
		}
		accountLister.ListReturns(listAccounts, nil)
		useCase := account.NewListAccountsUseCase(&accountLister, logger)

		result, err := useCase.Execute(ctx, userId)

		require.NoError(t, err)
		require.Equal(t, listAccountDtos, result)

		calledCtx, calledUserId := accountLister.ListArgsForCall(0)
		require.Equal(t, ctx, calledCtx)
		require.Equal(t, userId, calledUserId)
	})

	t.Run("returns an error if it fails to list accounts", func(t *testing.T) {
		accountLister := usecasesfakes.FakeAccountLister{}
		accountLister.ListReturns([]domain.Account{}, errors.New("oopsie"))
		useCase := account.NewListAccountsUseCase(&accountLister, logger)

		result, err := useCase.Execute(ctx, userId)

		require.Error(t, err, "oopsie")
		require.Zero(t, len(result))
	})
}
