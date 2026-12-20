package database_test

import (
	"context"
	"go.uber.org/zap"
	"testing"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"

	"github.com/pedrodbflores/personal-finance-tracker/adapters/database"
	"github.com/stretchr/testify/require"
)

func TestBudgetRepository(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userId := domain.Id(1)
	otherUserId := domain.Id(2)
	baseAccount := domain.Account{
		UserId:   userId,
		Name:     "Test Account",
		Type:     domain.AccountTypeBank,
		Currency: domain.ParseCurrency("USD"),
	}
	ym := domain.YearMonth{Year: 2025, Month: 3}

	newBudget := func(t *testing.T, accountId domain.Id, category string, amount domain.Money) domain.Budget {
		t.Helper()
		b, err := domain.NewBudget(accountId, category, ym, amount)
		require.NoError(t, err)
		return b
	}

	t.Run("it creates and gets a budget", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewBudgetRepository(db)

		id, err := repo.Create(ctx, userId, *accountId, newBudget(t, *accountId, "Groceries", domain.Money(40000)))
		require.NoError(t, err)
		require.Greater(t, *id, uint(0))

		b, err := repo.Get(ctx, userId, *accountId, *id)
		require.NoError(t, err)
		require.NotNil(t, b)
		require.Equal(t, *accountId, b.AccountId)
		require.Equal(t, "Groceries", b.Category)
		require.Equal(t, ym, b.Month)
		require.Equal(t, domain.Money(40000), b.Amount)
	})

	t.Run("create returns not found if the account belongs to another user", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewBudgetRepository(db)

		id, err := repo.Create(ctx, otherUserId, *accountId, newBudget(t, *accountId, "Groceries", domain.Money(40000)))
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Account", accountId.String()))
		require.Nil(t, id)
	})

	t.Run("get returns not found for a missing budget", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewBudgetRepository(db)

		b, err := repo.Get(ctx, userId, *accountId, 999)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Budget", "999"))
		require.Nil(t, b)
	})

	t.Run("get returns not found for a budget of another account", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		otherId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewBudgetRepository(db)

		id, err := repo.Create(ctx, userId, *accountId, newBudget(t, *accountId, "Groceries", domain.Money(40000)))
		require.NoError(t, err)

		b, err := repo.Get(ctx, userId, *otherId, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Budget", id.String()))
		require.Nil(t, b)
	})

	t.Run("get returns not found if the account belongs to another user", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewBudgetRepository(db)

		id, err := repo.Create(ctx, userId, *accountId, newBudget(t, *accountId, "Groceries", domain.Money(40000)))
		require.NoError(t, err)

		b, err := repo.Get(ctx, otherUserId, *accountId, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Budget", id.String()))
		require.Nil(t, b)
	})

	t.Run("it lists the budgets of an account", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		otherId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewBudgetRepository(db)

		_, err = repo.Create(ctx, userId, *accountId, newBudget(t, *accountId, "Groceries", domain.Money(40000)))
		require.NoError(t, err)
		_, err = repo.Create(ctx, userId, *accountId, newBudget(t, *accountId, "Rent", domain.Money(100000)))
		require.NoError(t, err)
		_, err = repo.Create(ctx, userId, *otherId, newBudget(t, *otherId, "Groceries", domain.Money(99900)))
		require.NoError(t, err)

		budgets, err := repo.List(ctx, userId, *accountId)
		require.NoError(t, err)
		require.Len(t, budgets, 2)
		require.Equal(t, "Groceries", budgets[0].Category)
		require.Equal(t, "Rent", budgets[1].Category)

		// another user cannot see the budgets either
		otherUserBudgets, err := repo.List(ctx, otherUserId, *accountId)
		require.NoError(t, err)
		require.Empty(t, otherUserBudgets)
	})

	t.Run("it updates the given fields of a budget", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewBudgetRepository(db)

		id, err := repo.Create(ctx, userId, *accountId, newBudget(t, *accountId, "Groceries", domain.Money(40000)))
		require.NoError(t, err)

		newAmount := domain.Money(50000)
		newCategory := "Food"
		newMonth := domain.YearMonth{Year: 2025, Month: 4}
		err = repo.Update(ctx, userId, *accountId, *id, domain.BudgetPatch{
			Amount:   &newAmount,
			Category: &newCategory,
			Month:    &newMonth,
		})
		require.NoError(t, err)

		b, err := repo.Get(ctx, userId, *accountId, *id)
		require.NoError(t, err)
		require.Equal(t, domain.Money(50000), b.Amount)
		require.Equal(t, "Food", b.Category)
		require.Equal(t, newMonth, b.Month)
	})

	t.Run("update returns not found for a missing budget", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewBudgetRepository(db)

		newAmount := domain.Money(50000)
		err = repo.Update(ctx, userId, *accountId, 999, domain.BudgetPatch{Amount: &newAmount})
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Budget", "999"))
	})

	t.Run("it deletes a budget", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewBudgetRepository(db)

		id, err := repo.Create(ctx, userId, *accountId, newBudget(t, *accountId, "Groceries", domain.Money(40000)))
		require.NoError(t, err)

		err = repo.Delete(ctx, userId, *accountId, *id)
		require.NoError(t, err)

		_, err = repo.Get(ctx, userId, *accountId, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Budget", id.String()))
	})

	t.Run("delete returns not found for a missing budget", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewBudgetRepository(db)

		err = repo.Delete(ctx, userId, *accountId, 999)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Budget", "999"))
	})

	t.Run("delete returns not found if the account belongs to another user", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accRepo := database.NewAccountRepository(db)
		accountId, err := accRepo.Create(ctx, baseAccount)
		require.NoError(t, err)
		repo := database.NewBudgetRepository(db)

		id, err := repo.Create(ctx, userId, *accountId, newBudget(t, *accountId, "Groceries", domain.Money(40000)))
		require.NoError(t, err)

		err = repo.Delete(ctx, otherUserId, *accountId, *id)
		require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Budget", id.String()))

		// the budget is untouched
		b, err := repo.Get(ctx, userId, *accountId, *id)
		require.NoError(t, err)
		require.NotNil(t, b)
	})
}
