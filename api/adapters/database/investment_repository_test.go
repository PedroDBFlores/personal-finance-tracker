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

func TestInvestmentRepository(t *testing.T) {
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

	newInvestment := func(accountId domain.Id) domain.Investment {
		inv, err := domain.NewInvestment(0, accountId, "Vanguard ETF", domain.ETF, domain.CurrencyUSD, time.Now(), nil)
		if err != nil {
			panic(err)
		}
		return inv
	}

	t.Run("it creates an investment in the database", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)

		id, err := repo.Create(ctx, userId, *accountId, newInvestment(*accountId))
		require.NoError(t, err)
		require.NotEqual(t, domain.Id(0), *id)

		inv, err := repo.Get(ctx, userId, *accountId, *id)
		require.NoError(t, err)
		require.NotNil(t, inv)
		require.Equal(t, *id, inv.Id)
		require.Equal(t, *accountId, inv.AccountId)
		require.Equal(t, "Vanguard ETF", inv.Name)
		require.Equal(t, domain.ETF, inv.Type)
		require.Equal(t, domain.Money(0), inv.CurrentValue)
		require.Equal(t, domain.CurrencyUSD, inv.Currency)
	})

	t.Run("create returns ResourceNotFoundError if the account belongs to another user", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)

		id, err := repo.Create(ctx, otherUserId, *accountId, newInvestment(*accountId))
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Account", accountId.String()))
		require.Nil(t, id)
	})

	t.Run("get returns ResourceNotFoundError if the investment doesn't exist", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)

		id := domain.NewId()
		inv, err := repo.Get(ctx, userId, domain.NewId(), id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Investment", id.String()))
		require.Nil(t, inv)
	})

	t.Run("get returns ResourceNotFoundError if the investment belongs to another account", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		otherAccount := baseAccount
		otherAccount.Name = "Other Brokerage"
		otherAccountId, err := accRepo.Create(ctx, otherAccount)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)
		id, err := repo.Create(ctx, userId, *accountId, newInvestment(*accountId))
		require.NoError(t, err)

		inv, err := repo.Get(ctx, userId, *otherAccountId, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Investment", id.String()))
		require.Nil(t, inv)
	})

	t.Run("get returns ResourceNotFoundError if the account belongs to another user", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)
		id, err := repo.Create(ctx, userId, *accountId, newInvestment(*accountId))
		require.NoError(t, err)

		inv, err := repo.Get(ctx, otherUserId, *accountId, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Investment", id.String()))
		require.Nil(t, inv)
	})

	t.Run("update applies only the given fields", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)
		id, err := repo.Create(ctx, userId, *accountId, newInvestment(*accountId))
		require.NoError(t, err)

		newName := "Renamed ETF"
		newValue := domain.Money(76000)
		err = repo.Update(ctx, userId, *accountId, *id, domain.InvestmentPatch{Name: &newName, CurrentValue: &newValue})
		require.NoError(t, err)

		inv, err := repo.Get(ctx, userId, *accountId, *id)
		require.NoError(t, err)
		require.Equal(t, "Renamed ETF", inv.Name)
		require.Equal(t, domain.Money(76000), inv.CurrentValue)
		require.Equal(t, domain.ETF, inv.Type)
	})

	t.Run("update can move the investment to another account", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountA, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		otherAccount := baseAccount
		otherAccount.Name = "Other Bank"
		accountB, err := accRepo.Create(ctx, otherAccount)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)
		id, err := repo.Create(ctx, userId, *accountA, newInvestment(*accountA))
		require.NoError(t, err)

		err = repo.Update(ctx, userId, *accountA, *id, domain.InvestmentPatch{AccountId: accountB})
		require.NoError(t, err)

		// gone from the old account, present in the new one
		_, err = repo.Get(ctx, userId, *accountA, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Investment", id.String()))
		moved, err := repo.Get(ctx, userId, *accountB, *id)
		require.NoError(t, err)
		require.Equal(t, *accountB, moved.AccountId)
	})

	t.Run("update cannot move the investment to an account of another user", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountA, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		foreignAccount := baseAccount
		foreignAccount.UserId = otherUserId
		foreignAccount.Name = "Foreign Bank"
		accountC, err := accRepo.Create(ctx, foreignAccount)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)
		id, err := repo.Create(ctx, userId, *accountA, newInvestment(*accountA))
		require.NoError(t, err)

		err = repo.Update(ctx, userId, *accountA, *id, domain.InvestmentPatch{AccountId: accountC})
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Account", accountC.String()))

		// the investment is untouched
		inv, err := repo.Get(ctx, userId, *accountA, *id)
		require.NoError(t, err)
		require.Equal(t, *accountA, inv.AccountId)
	})

	t.Run("update returns ResourceNotFoundError if the investment doesn't exist", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)

		id := domain.NewId()
		newName := "Nope"
		err = repo.Update(ctx, userId, domain.NewId(), id, domain.InvestmentPatch{Name: &newName})
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Investment", id.String()))
	})

	t.Run("list returns only the investments of the given account", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)
		firstId, err := repo.Create(ctx, userId, *accountId, newInvestment(*accountId))
		require.NoError(t, err)
		savings, err := domain.NewInvestment(0, *accountId, "Savings", domain.Savings, domain.CurrencyUSD, time.Now(), nil)
		require.NoError(t, err)
		secondId, err := repo.Create(ctx, userId, *accountId, savings)
		require.NoError(t, err)

		investments, err := repo.List(ctx, userId, *accountId)
		require.NoError(t, err)
		require.Len(t, investments, 2)
		require.Equal(t, *firstId, investments[0].Id)
		require.Equal(t, *secondId, investments[1].Id)

		other, err := repo.List(ctx, userId, domain.NewId())
		require.NoError(t, err)
		require.Empty(t, other)

		// another user cannot see the investments either
		otherUserInvestments, err := repo.List(ctx, otherUserId, *accountId)
		require.NoError(t, err)
		require.Empty(t, otherUserInvestments)
	})

	t.Run("delete removes the investment", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)
		id, err := repo.Create(ctx, userId, *accountId, newInvestment(*accountId))
		require.NoError(t, err)

		err = repo.Delete(ctx, userId, *accountId, *id)
		require.NoError(t, err)

		inv, err := repo.Get(ctx, userId, *accountId, *id)
		require.Error(t, err)
		require.Nil(t, inv)
	})

	t.Run("delete returns ResourceNotFoundError if the investment doesn't exist", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)

		id := domain.NewId()
		err = repo.Delete(ctx, userId, domain.NewId(), id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Investment", id.String()))
	})

	t.Run("delete returns ResourceNotFoundError if the account belongs to another user", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewInvestmentRepository(db)
		id, err := repo.Create(ctx, userId, *accountId, newInvestment(*accountId))
		require.NoError(t, err)

		err = repo.Delete(ctx, otherUserId, *accountId, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Investment", id.String()))

		// the investment is untouched
		inv, err := repo.Get(ctx, userId, *accountId, *id)
		require.NoError(t, err)
		require.NotNil(t, inv)
	})
}
