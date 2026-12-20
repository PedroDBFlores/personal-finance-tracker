package database

import (
	"context"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BudgetRepository struct {
	db *gorm.DB
}

func NewBudgetRepository(db *gorm.DB) BudgetRepository {
	return BudgetRepository{db: db}
}

func (r *BudgetRepository) Create(ctx context.Context, userId, accountId domain.Id, budget domain.Budget) (*domain.Id, error) {
	if err := ensureAccountOwned(ctx, r.db, userId, accountId); err != nil {
		return nil, err
	}
	budget.AccountId = accountId
	b := domainBudgetToDBBudget(budget)
	if err := gorm.G[Budget](r.db).Create(ctx, &b); err != nil {
		return nil, err
	}
	id := domain.Id(b.ID)
	return &id, nil
}

func (r *BudgetRepository) Update(ctx context.Context, userId, accountId domain.Id, id domain.Id, update domain.BudgetPatch) error {
	assignments := map[string]interface{}{}
	if update.Category != nil {
		assignments["category"] = *update.Category
	}
	if update.Month != nil {
		assignments["year"] = update.Month.Year
		assignments["month"] = update.Month.Month
	}
	if update.Amount != nil {
		assignments["amount"] = *update.Amount
	}
	if len(assignments) == 0 {
		return nil
	}
	if rowsAffected, err := gorm.G[Budget](r.db).
		Where("id = ? AND account_id = ? AND "+accountOwnershipSubquery, id, accountId, userId).
		Set(clause.Assignments(assignments)).Update(ctx); err != nil {
		return err
	} else if rowsAffected == 0 {
		return app_errors.NewResourceNotFoundError("Budget", id.String())
	}
	return nil
}

func (r *BudgetRepository) Get(ctx context.Context, userId, accountId domain.Id, id domain.Id) (*domain.Budget, error) {
	if b, err := gorm.G[Budget](r.db).Where("id = ? AND account_id = ? AND "+accountOwnershipSubquery, id, accountId, userId).First(ctx); err != nil {
		return nil, app_errors.NewResourceNotFoundError("Budget", id.String())
	} else {
		budget, err := dbBudgetToDomainBudget(b)
		if err != nil {
			return nil, err
		}
		return &budget, nil
	}
}

func (r *BudgetRepository) List(ctx context.Context, userId, accountId domain.Id) ([]domain.Budget, error) {
	budgets, err := gorm.G[Budget](r.db).Where("account_id = ? AND "+accountOwnershipSubquery, accountId, userId).Find(ctx)
	if err != nil {
		return []domain.Budget{}, err
	}
	modelBudgets := make([]domain.Budget, 0, len(budgets))
	for _, b := range budgets {
		budget, err := dbBudgetToDomainBudget(b)
		if err != nil {
			return nil, err
		}
		modelBudgets = append(modelBudgets, budget)
	}
	return modelBudgets, nil
}

func (r *BudgetRepository) Delete(ctx context.Context, userId, accountId domain.Id, id domain.Id) error {
	if rowsAffected, err := gorm.G[Budget](r.db).Where("id = ? AND account_id = ? AND "+accountOwnershipSubquery, id, accountId, userId).Delete(ctx); err != nil {
		return err
	} else if rowsAffected == 0 {
		return app_errors.NewResourceNotFoundError("Budget", id.String())
	}
	return nil
}

func dbBudgetToDomainBudget(b Budget) (domain.Budget, error) {
	d, err := domain.NewBudget(
		domain.Id(b.AccountId),
		b.Category,
		domain.YearMonth{Year: b.Year, Month: b.Month},
		b.Amount,
	)
	if err != nil {
		return domain.Budget{}, err
	}
	d.Id = domain.Id(b.ID)
	return d, nil
}

func domainBudgetToDBBudget(b domain.Budget) Budget {
	return Budget{
		ID:        uint(b.Id),
		AccountId: uint(b.AccountId),
		Category:  b.Category,
		Year:      b.Month.Year,
		Month:     b.Month.Month,
		Amount:    b.Amount,
	}
}
