package database_test

import (
	"context"
	"testing"
	"time"

	"github.com/pedrodbflores/personal-finance-tracker/adapters/database"
	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Cross-user isolation: data owned by one user must be invisible and
// untouchable by another user, at the repository level.

func TestCrossUserIsolation(t *testing.T) {
	logger := zap.NewExample()
	ctx := context.TODO()
	userA := domain.Id(1)
	userB := domain.Id(2)

	// setup returns the ids of an account owned by userA with one movement,
	// one investment and one investment transaction.
	setup := func(t *testing.T) (*gorm.DB, domain.Id, domain.Id, domain.Id) {
		t.Helper()
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		accountRepo := database.NewAccountRepository(db)
		accountId, err := accountRepo.Create(ctx, domain.Account{
			UserId: userA, Name: "A Bank", Type: domain.AccountTypeBank, Currency: domain.CurrencyEUR, CreatedAt: time.Now(),
		})
		require.NoError(t, err)
		movementRepo := database.NewMovementRepository(db)
		movementId, err := movementRepo.Create(ctx, userA, *accountId, domain.Movement{
			Description: "Salary", Value: domain.Money(100000), Type: domain.MovementTypeCredit, Date: time.Now(),
		})
		require.NoError(t, err)
		investmentRepo := database.NewInvestmentRepository(db)
		investmentId, err := investmentRepo.Create(ctx, userA, *accountId, domain.Investment{
			Name: "ETF", Type: domain.ETF, Currency: domain.CurrencyUSD, PurchaseDate: time.Now(),
		})
		require.NoError(t, err)
		txRepo := database.NewInvestmentTransactionRepository(db)
		_, err = txRepo.Create(ctx, userA, *accountId, *investmentId, domain.InvestmentTransaction{
			Type: domain.Buy, Quantity: domain.Money(1000), Price: domain.Money(10000), Date: time.Now(),
		})
		require.NoError(t, err)
		return db, *accountId, *movementId, *investmentId
	}

	t.Run("account list is scoped per user", func(t *testing.T) {
		db, _, _, _ := setup(t)
		repo := database.NewAccountRepository(db)

		accountsA, err := repo.List(ctx, userA)
		require.NoError(t, err)
		require.Len(t, accountsA, 1)

		accountsB, err := repo.List(ctx, userB)
		require.NoError(t, err)
		require.Empty(t, accountsB)
	})

	t.Run("user B cannot get, update or delete user A's account", func(t *testing.T) {
		db, accountId, _, _ := setup(t)
		repo := database.NewAccountRepository(db)

		_, err := repo.Get(ctx, userB, accountId)
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})

		name := "Hacked"
		err = repo.Update(ctx, userB, accountId, domain.AccountPatch{Name: &name})
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})

		err = repo.Delete(ctx, userB, accountId)
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})

		// user A's account is untouched
		acc, err := repo.Get(ctx, userA, accountId)
		require.NoError(t, err)
		require.Equal(t, "A Bank", acc.Name)
	})

	t.Run("user B cannot read or mutate user A's movements", func(t *testing.T) {
		db, accountId, movementId, _ := setup(t)
		repo := database.NewMovementRepository(db)

		_, err := repo.Get(ctx, userB, accountId, movementId)
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})

		list, err := repo.List(ctx, userB, accountId)
		require.NoError(t, err)
		require.Empty(t, list)

		desc := "Hacked"
		err = repo.Update(ctx, userB, accountId, movementId, domain.MovementPatch{Description: &desc})
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})

		err = repo.Delete(ctx, userB, accountId, movementId)
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})

		months, err := repo.ListMonths(ctx, userB, accountId)
		require.NoError(t, err)
		require.Empty(t, months)
	})

	t.Run("user B cannot create data in user A's account", func(t *testing.T) {
		db, accountId, _, investmentId := setup(t)
		movementRepo := database.NewMovementRepository(db)
		investmentRepo := database.NewInvestmentRepository(db)
		budgetRepo := database.NewBudgetRepository(db)
		txRepo := database.NewInvestmentTransactionRepository(db)

		_, err := movementRepo.Create(ctx, userB, accountId, domain.Movement{
			Description: "Injected", Value: domain.Money(100), Type: domain.MovementTypeDebit, Date: time.Now(),
		})
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})

		_, err = investmentRepo.Create(ctx, userB, accountId, domain.Investment{
			Name: "Injected", Type: domain.ETF, Currency: domain.CurrencyUSD, PurchaseDate: time.Now(),
		})
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})

		_, err = budgetRepo.Create(ctx, userB, accountId, domain.Budget{
			Category: "Food", Month: domain.YearMonth{Year: 2024, Month: 1}, Amount: domain.Money(10000),
		})
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})

		_, err = txRepo.Create(ctx, userB, accountId, investmentId, domain.InvestmentTransaction{
			Type: domain.Buy, Quantity: domain.Money(100), Price: domain.Money(1000), Date: time.Now(),
		})
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})
	})

	t.Run("user B cannot read user A's investment transactions", func(t *testing.T) {
		db, accountId, _, investmentId := setup(t)
		repo := database.NewInvestmentTransactionRepository(db)

		list, err := repo.List(ctx, userB, accountId, investmentId)
		require.NoError(t, err)
		require.Empty(t, list)
	})

	t.Run("user A cannot move an investment into user B's account", func(t *testing.T) {
		db, _, _, investmentId := setup(t)
		accountRepo := database.NewAccountRepository(db)
		accountB, err := accountRepo.Create(ctx, domain.Account{
			UserId: userB, Name: "B Bank", Type: domain.AccountTypeBank, Currency: domain.CurrencyEUR, CreatedAt: time.Now(),
		})
		require.NoError(t, err)

		// user A's account id, needed as the source scope
		accountsA, err := accountRepo.List(ctx, userA)
		require.NoError(t, err)
		require.Len(t, accountsA, 1)

		investmentRepo := database.NewInvestmentRepository(db)
		err = investmentRepo.Update(ctx, userA, accountsA[0].Id, investmentId, domain.InvestmentPatch{AccountId: accountB})
		require.ErrorAs(t, err, &app_errors.ResourceNotFoundError{})
	})
}
