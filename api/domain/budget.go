package domain

import "strings"

// Budget represents a monthly spending budget for a movement category on an account.
type Budget struct {
	// Id represents the unique budget identifier.
	Id Id
	// AccountId links the budget to an account.
	AccountId Id
	// Category is the movement category the budget applies to (e.g. "Groceries").
	Category string
	// Month identifies the calendar month the budget applies to.
	Month YearMonth
	// Amount is the budgeted spending limit. Last two digits are cents.
	Amount Money
}

// NewBudget creates a new Budget based on the provided parameters.
// It returns a ValidationError if the category is empty or longer than
// 64 characters, or the amount is negative.
func NewBudget(accountId Id, category string, month YearMonth, amount Money) (Budget, error) {
	category = strings.TrimSpace(category)
	if category == "" {
		return Budget{}, newValidationError("budget category is required")
	}
	if len(category) > 64 {
		return Budget{}, newValidationError("budget category must be at most 64 characters")
	}
	if amount < 0 {
		return Budget{}, newValidationError("budget amount must not be negative")
	}
	return Budget{
		AccountId: accountId,
		Category:  category,
		Month:     month,
		Amount:    amount,
	}, nil
}

// BudgetPatch represents the fields to modify on a Budget. Nil fields are left unchanged.
type BudgetPatch struct {
	// Category replaces the budget category when set.
	Category *string
	// Month replaces the budget month when set.
	Month *YearMonth
	// Amount replaces the budget amount when set.
	Amount *Money
}
