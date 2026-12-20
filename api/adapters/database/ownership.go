package database

import (
	"context"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"gorm.io/gorm"
)

// accountOwnershipSubquery scopes a child row (movement, investment, budget,
// investment transaction) to an account owned by the given user. Use it as:
//
//	Where("... AND "+accountOwnershipSubquery, ..., userId)
const accountOwnershipSubquery = "account_id IN (SELECT id FROM accounts WHERE user_id = ?)"

// ensureAccountOwned returns a ResourceNotFoundError unless the account exists
// and belongs to the user. Child repositories call it before creating rows so
// a user cannot add data to another user's account by guessing its id.
func ensureAccountOwned(ctx context.Context, db *gorm.DB, userId, accountId domain.Id) error {
	if _, err := gorm.G[Account](db).Where("id = ? AND user_id = ?", accountId, userId).First(ctx); err != nil {
		return app_errors.NewResourceNotFoundError("Account", accountId.String())
	}
	return nil
}
