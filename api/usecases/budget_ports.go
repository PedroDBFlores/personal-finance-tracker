package usecases

import (
	"context"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
)

// Budget ports are scoped by the authenticated user and the parent account.

//counterfeiter:generate . BudgetCreator
type BudgetCreator interface {
	Create(ctx context.Context, userId, accountId domain.Id, budget domain.Budget) (*domain.Id, error)
}

//counterfeiter:generate . BudgetUpdater
type BudgetUpdater interface {
	Update(ctx context.Context, userId, accountId, id domain.Id, update domain.BudgetPatch) error
}

//counterfeiter:generate . BudgetGetter
type BudgetGetter interface {
	Get(ctx context.Context, userId, accountId, id domain.Id) (*domain.Budget, error)
}

//counterfeiter:generate . BudgetLister
type BudgetLister interface {
	List(ctx context.Context, userId, accountId domain.Id) ([]domain.Budget, error)
}

//counterfeiter:generate . BudgetDeleter
type BudgetDeleter interface {
	Delete(ctx context.Context, userId, accountId, id domain.Id) error
}
