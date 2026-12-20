package usecases

import (
	"context"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
)

// Account ports are scoped by the authenticated user: every method takes the
// user id, enforced in the repository via the accounts.user_id column.

//counterfeiter:generate . AccountCreator
type AccountCreator interface {
	Create(ctx context.Context, account domain.Account) (*domain.Id, error)
}

//counterfeiter:generate . AccountUpdater
type AccountUpdater interface {
	Update(ctx context.Context, userId, id domain.Id, update domain.AccountPatch) error
}

//counterfeiter:generate . AccountGetter
type AccountGetter interface {
	Get(ctx context.Context, userId, id domain.Id) (*domain.Account, error)
}

//counterfeiter:generate . AccountLister
type AccountLister interface {
	List(ctx context.Context, userId domain.Id) ([]domain.Account, error)
}

//counterfeiter:generate . AccountDeleter
type AccountDeleter interface {
	Delete(ctx context.Context, userId, id domain.Id) error
}
