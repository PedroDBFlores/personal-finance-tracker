package database

import (
	"context"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"gorm.io/gorm/clause"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"gorm.io/gorm"
)

type AccountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) AccountRepository {
	return AccountRepository{db}
}

func (r *AccountRepository) Create(ctx context.Context, account domain.Account) (*domain.Id, error) {
	acc := domainAccountToDBAccount(account)
	if err := gorm.G[Account](r.db).Create(ctx, &acc); err != nil {
		return nil, err
	}
	id := domain.Id(acc.ID)
	return &id, nil
}

func (r *AccountRepository) Update(ctx context.Context, userId, id domain.Id, update domain.AccountPatch) error {
	assignments := map[string]interface{}{}
	if update.Name != nil {
		assignments["name"] = *update.Name
	}
	if update.Type != nil {
		assignments["type"] = *update.Type
	}
	if update.Currency != nil {
		assignments["currency"] = *update.Currency
	}
	if update.CreatedAt != nil {
		assignments["created_at"] = *update.CreatedAt
	}
	if len(assignments) == 0 {
		return nil
	}
	if rowsAffected, err := gorm.G[Account](r.db).Where("id = ? AND user_id = ?", id, userId).Set(clause.Assignments(assignments)).Update(ctx); err != nil {
		return err
	} else if rowsAffected == 0 {
		return app_errors.NewResourceNotFoundError("Account", id.String())
	}
	return nil
}

func (r *AccountRepository) Get(ctx context.Context, userId, id domain.Id) (*domain.Account, error) {
	if acc, err := gorm.G[Account](r.db).Where("id = ? AND user_id = ?", id, userId).First(ctx); err != nil {
		return nil, app_errors.NewResourceNotFoundError("Account", id.String())
	} else {
		account := dbAccountToDomainAccount(acc)
		return &account, nil
	}
}

func (r *AccountRepository) List(ctx context.Context, userId domain.Id) ([]domain.Account, error) {
	accounts, err := gorm.G[Account](r.db).Where("user_id = ?", userId).Find(ctx)
	if err != nil {
		return []domain.Account{}, err
	}
	var modelAccounts []domain.Account
	for _, acc := range accounts {
		modelAccounts = append(modelAccounts, dbAccountToDomainAccount(acc))
	}

	return modelAccounts, nil
}

func (r *AccountRepository) Delete(ctx context.Context, userId, id domain.Id) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// verify ownership first: the cascade below must never touch another
		// user's data
		if _, err := gorm.G[Account](tx).Where("id = ? AND user_id = ?", id, userId).First(ctx); err != nil {
			return app_errors.NewResourceNotFoundError("Account", id.String())
		}
		// cascade: transactions of the account's investments, then the
		// investments, the movements, and finally the account itself
		if _, err := gorm.G[InvestmentTransaction](tx).
			Where("investment_id IN (?)", tx.Model(&Investment{}).Select("id").Where("account_id = ?", id)).
			Delete(ctx); err != nil {
			return err
		}
		if _, err := gorm.G[Investment](tx).Where("account_id = ?", id).Delete(ctx); err != nil {
			return err
		}
		if _, err := gorm.G[Movement](tx).Where("account_id = ?", id).Delete(ctx); err != nil {
			return err
		}
		if _, err := gorm.G[Account](tx).Where("id = ?", id).Delete(ctx); err != nil {
			return err
		}
		return nil
	})
}

func dbAccountToDomainAccount(account Account) domain.Account {
	return domain.Account{
		Id:        domain.Id(account.ID),
		UserId:    domain.Id(account.UserId),
		Name:      account.Name,
		Type:      domain.AccountType(account.Type),
		Currency:  account.Currency,
		CreatedAt: account.CreatedAt,
	}
}

func domainAccountToDBAccount(modelAccount domain.Account) Account {
	return Account{
		ID:        uint(modelAccount.Id),
		UserId:    uint(modelAccount.UserId),
		Name:      modelAccount.Name,
		Type:      DbAccountType(modelAccount.Type),
		Currency:  modelAccount.Currency,
		CreatedAt: modelAccount.CreatedAt,
	}
}
