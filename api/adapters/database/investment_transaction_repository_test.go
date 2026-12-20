package database_test

import (
	"context"
	"go.uber.org/zap"
	"testing"
	"time"

	"github.com/pedrodbflores/personal-finance-tracker/adapters/database"
	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/stretchr/testify/require"
)

func TestInvestmentTransactionRepository(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.Id(1)
	otherUserId := domain.Id(2)
	baseAccount := domain.Account{
		UserId:    userId,
		Name:      "Test Account",
		Type:      domain.AccountTypeBrokerage,
		Currency:  domain.ParseCurrency("USD"),
		CreatedAt: time.Now(),
	}

	// setup creates an account owned by userId, a second account owned by the
	// same user (to exercise cross-account scoping), and an investment in the
	// first account. It returns both account ids, the investment id and the
	// repositories.
	setup := func(t *testing.T) (domain.Id, domain.Id, domain.Id, database.InvestmentRepository, database.InvestmentTransactionRepository) {
		t.Helper()
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		otherAccount := baseAccount
		otherAccount.Name = "Other Brokerage"
		otherAccountId, err := accRepo.Create(ctx, otherAccount)
		require.NoError(t, err)
		invRepo := database.NewInvestmentRepository(db)
		inv, err := domain.NewInvestment(0, *accountId, "Vanguard ETF", domain.ETF, domain.CurrencyUSD, time.Now(), nil)
		require.NoError(t, err)
		investmentId, err := invRepo.Create(ctx, userId, *accountId, inv)
		require.NoError(t, err)
		return *accountId, *otherAccountId, *investmentId, invRepo, database.NewInvestmentTransactionRepository(db)
	}

	newTx := func(investmentId domain.Id) domain.InvestmentTransaction {
		tx, err := domain.NewInvestmentTransaction(0, investmentId, domain.Buy, 0, domain.Money(1000), domain.Money(10000), time.Now(), "Initial Buy")
		if err != nil {
			panic(err)
		}
		return tx
	}

	t.Run("it creates a transaction in the database", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)

		id, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)
		require.NotEqual(t, domain.Id(0), *id)

		tx, err := repo.Get(ctx, userId, accountId, investmentId, *id)
		require.NoError(t, err)
		require.NotNil(t, tx)
		require.Equal(t, *id, tx.Id)
		require.Equal(t, investmentId, tx.InvestmentId)
		require.Equal(t, domain.Buy, tx.Type)
		require.Equal(t, domain.Money(1000), tx.Quantity)
		require.Equal(t, domain.Money(10000), tx.Price)
		require.Equal(t, "Initial Buy", tx.Description)
	})

	t.Run("create returns ResourceNotFoundError if the investment belongs to another account", func(t *testing.T) {
		_, otherAccountId, investmentId, _, repo := setup(t)

		id, err := repo.Create(ctx, userId, otherAccountId, investmentId, newTx(investmentId))
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Investment", investmentId.String()))
		require.Nil(t, id)
	})

	t.Run("create returns ResourceNotFoundError if the account belongs to another user", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)

		id, err := repo.Create(ctx, otherUserId, accountId, investmentId, newTx(investmentId))
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Account", accountId.String()))
		require.Nil(t, id)
	})

	t.Run("get returns ResourceNotFoundError if the transaction doesn't exist", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)

		id := domain.NewId()
		tx, err := repo.Get(ctx, userId, accountId, investmentId, id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("InvestmentTransaction", id.String()))
		require.Nil(t, tx)
	})

	t.Run("get returns ResourceNotFoundError if the transaction belongs to another investment", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)
		id, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)

		tx, err := repo.Get(ctx, userId, accountId, domain.NewId(), *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("InvestmentTransaction", id.String()))
		require.Nil(t, tx)
	})

	t.Run("get returns ResourceNotFoundError if the investment belongs to another account", func(t *testing.T) {
		accountId, otherAccountId, investmentId, _, repo := setup(t)
		id, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)

		tx, err := repo.Get(ctx, userId, otherAccountId, investmentId, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("InvestmentTransaction", id.String()))
		require.Nil(t, tx)
	})

	t.Run("get returns ResourceNotFoundError if the account belongs to another user", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)
		id, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)

		tx, err := repo.Get(ctx, otherUserId, accountId, investmentId, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("InvestmentTransaction", id.String()))
		require.Nil(t, tx)
	})

	t.Run("update applies only the given fields", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)
		id, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)

		newDescription := "Updated"
		newPrice := domain.Money(12000)
		err = repo.Update(ctx, userId, accountId, investmentId, *id, domain.InvestmentTransactionPatch{Description: &newDescription, Price: &newPrice})
		require.NoError(t, err)

		tx, err := repo.Get(ctx, userId, accountId, investmentId, *id)
		require.NoError(t, err)
		require.Equal(t, "Updated", tx.Description)
		require.Equal(t, domain.Money(12000), tx.Price)
		require.Equal(t, domain.Buy, tx.Type)
		require.Equal(t, domain.Money(1000), tx.Quantity)
	})

	t.Run("update returns ResourceNotFoundError if the transaction doesn't exist", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)

		id := domain.NewId()
		newPrice := domain.Money(12000)
		err := repo.Update(ctx, userId, accountId, investmentId, id, domain.InvestmentTransactionPatch{Price: &newPrice})
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("InvestmentTransaction", id.String()))
	})

	t.Run("update returns ResourceNotFoundError if the investment belongs to another account", func(t *testing.T) {
		accountId, otherAccountId, investmentId, _, repo := setup(t)
		id, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)

		newPrice := domain.Money(12000)
		err = repo.Update(ctx, userId, otherAccountId, investmentId, *id, domain.InvestmentTransactionPatch{Price: &newPrice})
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("InvestmentTransaction", id.String()))
	})

	t.Run("list returns only the transactions of the given investment", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)
		firstId, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)
		sell, err := domain.NewInvestmentTransaction(0, investmentId, domain.Sell, 0, domain.Money(200), domain.Money(12000), time.Now(), "Sell")
		require.NoError(t, err)
		secondId, err := repo.Create(ctx, userId, accountId, investmentId, sell)
		require.NoError(t, err)

		txs, err := repo.List(ctx, userId, accountId, investmentId)
		require.NoError(t, err)
		require.Len(t, txs, 2)
		require.Equal(t, *firstId, txs[0].Id)
		require.Equal(t, *secondId, txs[1].Id)

		other, err := repo.List(ctx, userId, accountId, domain.NewId())
		require.NoError(t, err)
		require.Empty(t, other)
	})

	t.Run("list returns empty if the investment belongs to another account", func(t *testing.T) {
		accountId, otherAccountId, investmentId, _, repo := setup(t)
		_, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)

		txs, err := repo.List(ctx, userId, otherAccountId, investmentId)
		require.NoError(t, err)
		require.Empty(t, txs)
	})

	t.Run("list returns empty if the account belongs to another user", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)
		_, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)

		txs, err := repo.List(ctx, otherUserId, accountId, investmentId)
		require.NoError(t, err)
		require.Empty(t, txs)
	})

	t.Run("delete removes the transaction", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)
		id, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)

		err = repo.Delete(ctx, userId, accountId, investmentId, *id)
		require.NoError(t, err)

		tx, err := repo.Get(ctx, userId, accountId, investmentId, *id)
		require.Error(t, err)
		require.Nil(t, tx)
	})

	t.Run("delete returns ResourceNotFoundError if the transaction doesn't exist", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)

		id := domain.NewId()
		err := repo.Delete(ctx, userId, accountId, investmentId, id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("InvestmentTransaction", id.String()))
	})

	t.Run("delete returns ResourceNotFoundError if the investment belongs to another account", func(t *testing.T) {
		accountId, otherAccountId, investmentId, _, repo := setup(t)
		id, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)

		err = repo.Delete(ctx, userId, otherAccountId, investmentId, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("InvestmentTransaction", id.String()))

		// the transaction is untouched
		tx, err := repo.Get(ctx, userId, accountId, investmentId, *id)
		require.NoError(t, err)
		require.NotNil(t, tx)
	})

	t.Run("delete returns ResourceNotFoundError if the account belongs to another user", func(t *testing.T) {
		accountId, _, investmentId, _, repo := setup(t)
		id, err := repo.Create(ctx, userId, accountId, investmentId, newTx(investmentId))
		require.NoError(t, err)

		err = repo.Delete(ctx, otherUserId, accountId, investmentId, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("InvestmentTransaction", id.String()))

		// the transaction is untouched
		tx, err := repo.Get(ctx, userId, accountId, investmentId, *id)
		require.NoError(t, err)
		require.NotNil(t, tx)
	})
}
