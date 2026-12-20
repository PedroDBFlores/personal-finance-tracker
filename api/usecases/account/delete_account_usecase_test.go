package account_test

import (
	"context"
	"go.uber.org/zap"
	"testing"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/account"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/usecasesfakes"
	"github.com/stretchr/testify/require"
)

func TestDeleteAccountUseCase(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.NewId()
	id := domain.NewId()

	t.Run("deletes an account successfully", func(t *testing.T) {
		accountDeleter := usecasesfakes.FakeAccountDeleter{}
		accountDeleter.DeleteReturns(nil)
		useCase := account.NewDeleteAccountUseCase(&accountDeleter, logger)

		err := useCase.Execute(ctx, userId, id)
		require.NoError(t, err)

		ctxArg, calledUserId, calledId := accountDeleter.DeleteArgsForCall(0)
		require.Equal(t, ctx, ctxArg)
		require.Equal(t, userId, calledUserId)
		require.Equal(t, id, calledId)
	})

	t.Run("it returns an error if it fails to delete an account", func(t *testing.T) {
		accountDeleter := usecasesfakes.FakeAccountDeleter{}
		accountDeleter.DeleteReturns(app_errors.NewResourceNotFoundError("Account", id.String()))
		useCase := account.NewDeleteAccountUseCase(&accountDeleter, logger)

		err := useCase.Execute(ctx, userId, id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Account", id.String()))
	})
}
