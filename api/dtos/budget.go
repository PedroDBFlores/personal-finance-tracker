package dtos

import (
	"github.com/pedrodbflores/personal-finance-tracker/domain"
)

type CreateBudgetDto struct {
	// Category is the movement category the budget applies to (e.g. "Groceries").
	Category string
	// Year is the full calendar year (e.g., 2025).
	Year int
	// Month is the calendar month, 1-12.
	Month int
	// Amount is the budgeted spending limit. Last two digits are cents.
	Amount domain.Money
}

func NewCreateBudgetDto(category string, year, month int, amount domain.Money) CreateBudgetDto {
	return CreateBudgetDto{Category: category, Year: year, Month: month, Amount: amount}
}

type BudgetDto struct {
	domain.Budget
}

func NewBudgetDto(b domain.Budget) BudgetDto {
	return BudgetDto{b}
}
