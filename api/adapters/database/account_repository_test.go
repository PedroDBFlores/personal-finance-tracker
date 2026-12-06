package database_test

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/pedrodbflores/personal-finance-tracker/adapters/database"
	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/stretchr/testify/require"
)

func ptr[T any](v T) *T { return &v }

func TestAccountRepository(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.TODO()
	t.Run("it creates a new account", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		repo := database.NewAccountRepository(db)
		now := time.Now()
		account := domain.Account{
			Name:      "Random Bank",
			Type:      domain.AccountTypeBank,
			Currency:  domain.CurrencyEUR,
			CreatedAt: now,
		}

		id, err := repo.Create(ctx, account)
		require.NoError(t, err)
		require.Greater(t, *id, uint(0))

		acc, err := repo.Get(ctx, *id)
		require.NoError(t, err)
		require.NotNil(t, acc)
		require.Equal(t, *id, acc.Id)
		require.Equal(t, "Random Bank", acc.Name)
		require.Equal(t, domain.AccountTypeBank, acc.Type)
		require.Equal(t, domain.CurrencyEUR, acc.Currency)
		require.WithinDuration(t, now, acc.CreatedAt, 0)
	})

	t.Run("get", func(t *testing.T) {
		t.Run("it gets an account by id", func(t *testing.T) {
			db, err := getInMemoryDatabase(t, logger)
			require.NoError(t, err)
			repo := database.NewAccountRepository(db)
			now := time.Now()
			account := domain.Account{
				Name:      "Random Bank",
				Type:      domain.AccountTypeBank,
				Currency:  domain.CurrencyEUR,
				CreatedAt: now,
			}
			id, err := repo.Create(ctx, account)
			require.NoError(t, err)
			require.Greater(t, *id, uint(0))

			acc, err := repo.Get(ctx, *id)

			require.NoError(t, err)
			require.Equal(t, *id, acc.Id)
			require.Equal(t, "Random Bank", acc.Name)
			require.Equal(t, domain.AccountTypeBank, acc.Type)
			require.Equal(t, domain.CurrencyEUR, acc.Currency)
			require.WithinDuration(t, now, acc.CreatedAt, 0)
		})

		t.Run("returns ResourceNotFoundError if the account doesn't exist", func(t *testing.T) {
			db, err := getInMemoryDatabase(t, logger)
			require.NoError(t, err)
			repo := database.NewAccountRepository(db)

			id := domain.NewId()
			acc, err := repo.Get(ctx, id)
			require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Account", id.String()))
			require.Nil(t, acc)
		})
	})

	t.Run("update", func(t *testing.T) {
		t.Run("it updates the given fields of an account", func(t *testing.T) {
			db, err := getInMemoryDatabase(t, logger)
			require.NoError(t, err)
			repo := database.NewAccountRepository(db)
			now := time.Now()
			account := domain.Account{
				Name:      "Random Bank",
				Type:      domain.AccountTypeBank,
				Currency:  domain.CurrencyEUR,
				CreatedAt: now,
			}

			id, err := repo.Create(ctx, account)
			require.NoError(t, err)
			require.NotEqual(t, domain.Id(0), id)

			err = repo.Update(ctx, *id, domain.AccountPatch{
				Name: ptr("Right Bank"),
			})
			require.NoError(t, err)

			updatedAcc, err := repo.Get(ctx, *id)
			require.NoError(t, err)
			require.Equal(t, "Right Bank", updatedAcc.Name)
			require.Equal(t, domain.AccountTypeBank, updatedAcc.Type)
			require.Equal(t, domain.CurrencyEUR, updatedAcc.Currency)
		})

		t.Run("returns ResourceNotFoundError if updating a non-existent account", func(t *testing.T) {
			db, err := getInMemoryDatabase(t, logger)
			require.NoError(t, err)
			repo := database.NewAccountRepository(db)

			err = repo.Update(ctx, domain.Id(999), domain.AccountPatch{
				Name: ptr("New Name"),
			})
			require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Account", "999"))
		})
	})

	t.Run("lists all accounts", func(t *testing.T) {
		db, err := getInMemoryDatabase(t, logger)
		require.NoError(t, err)
		repo := database.NewAccountRepository(db)
		now := time.Now()
		accountOne := domain.Account{
			Name:      "Random Bank",
			Type:      domain.AccountTypeBank,
			Currency:  domain.CurrencyEUR,
			CreatedAt: now,
		}
		accountTwo := domain.Account{
			Name:      "A fine brokerage",
			Type:      domain.AccountTypeBrokerage,
			Currency:  domain.CurrencyUSD,
			CreatedAt: now,
		}

		repo.Create(ctx, accountOne)
		repo.Create(ctx, accountTwo)

		accounts, err := repo.List(ctx)

		require.NoError(t, err)
		require.Len(t, accounts, 2)
		require.Equal(t, "Random Bank", accounts[0].Name)
		require.Equal(t, domain.AccountTypeBank, accounts[0].Type)
		require.Equal(t, domain.CurrencyEUR, accounts[0].Currency)
		require.WithinDuration(t, now, accounts[0].CreatedAt, 0)
		require.Equal(t, "A fine brokerage", accounts[1].Name)
		require.Equal(t, domain.AccountTypeBrokerage, accounts[1].Type)
		require.Equal(t, domain.CurrencyUSD, accounts[1].Currency)
		require.WithinDuration(t, now, accounts[1].CreatedAt, 0)
	})

	t.Run("delete", func(t *testing.T) {
		t.Run("deletes an account by id", func(t *testing.T) {
			db, err := getInMemoryDatabase(t, logger)
			require.NoError(t, err)
			repo := database.NewAccountRepository(db)
			now := time.Now()
			account := domain.Account{
				Name:      "Random Bank",
				Type:      domain.AccountTypeBank,
				Currency:  domain.CurrencyEUR,
				CreatedAt: now,
			}
			id, err := repo.Create(ctx, account)
			require.NoError(t, err)

			err = repo.Delete(ctx, *id)
			require.NoError(t, err)

			acc, err := repo.Get(ctx, *id)
			require.Error(t, err)
			require.Nil(t, acc)
		})

		t.Run("returns ResourceNotFoundError if the account doesn't exist", func(t *testing.T) {
			db, err := getInMemoryDatabase(t, logger)
			require.NoError(t, err)
			repo := database.NewAccountRepository(db)

			id := domain.NewId()
			err = repo.Delete(ctx, id)

			require.ErrorIs(t, err, app_errors.NewResourceNotFoundError("Account", id.String()))
		})

		t.Run("cascades the delete to movements, investments and investment transactions", func(t *testing.T) {
			db, err := getInMemoryDatabase(t, logger)
			require.NoError(t, err)
			repo := database.NewAccountRepository(db)
			movementRepo := database.NewMovementRepository(db)
			investmentRepo := database.NewInvestmentRepository(db)
			txRepo := database.NewInvestmentTransactionRepository(db)
			now := time.Now()

			accountId, err := repo.Create(ctx, domain.Account{
				Name:      "Random Bank",
				Type:      domain.AccountTypeBank,
				Currency:  domain.CurrencyEUR,
				CreatedAt: now,
			})
			require.NoError(t, err)

			_, err = movementRepo.Create(ctx, *accountId, domain.Movement{
				Description: "Salary",
				Value:       domain.Money(100000),
				Type:        domain.MovementTypeCredit,
				Date:        now,
			})
			require.NoError(t, err)

			investmentId, err := investmentRepo.Create(ctx, *accountId, domain.Investment{
				Name:         "Vanguard ETF",
				Type:         domain.ETF,
				Currency:     domain.CurrencyUSD,
				PurchaseDate: now,
			})
			require.NoError(t, err)

			_, err = txRepo.Create(ctx, *accountId, *investmentId, domain.InvestmentTransaction{
				Type:        domain.Deposit,
				Amount:      domain.Money(50000),
				Quantity:    domain.Money(0),
				Price:       domain.Money(0),
				Date:        now,
				Description: "Initial deposit",
			})
			require.NoError(t, err)

			err = repo.Delete(ctx, *accountId)
			require.NoError(t, err)

			movements, err := movementRepo.List(ctx, *accountId)
			require.NoError(t, err)
			require.Empty(t, movements)

			investments, err := investmentRepo.List(ctx, *accountId)
			require.NoError(t, err)
			require.Empty(t, investments)

			txs, err := txRepo.List(ctx, *accountId, *investmentId)
			require.NoError(t, err)
			require.Empty(t, txs)
		})
	})
}
