package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestNewBudget(t *testing.T) {
	accountId := NewId()
	ym := YearMonth{Year: 2025, Month: 3}

	t.Run("creates a valid budget", func(t *testing.T) {
		b, err := NewBudget(accountId, "Groceries", ym, Money(40000))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if b.AccountId != accountId {
			t.Errorf("Expected AccountId %s, got %s", accountId.String(), b.AccountId.String())
		}
		if b.Category != "Groceries" {
			t.Errorf("Expected Category Groceries, got %q", b.Category)
		}
		if b.Month != ym {
			t.Errorf("Expected Month %v, got %v", ym, b.Month)
		}
		if b.Amount != Money(40000) {
			t.Errorf("Expected Amount 40000, got %v", b.Amount)
		}
	})

	t.Run("trims surrounding whitespace from the category", func(t *testing.T) {
		b, err := NewBudget(accountId, "  Groceries  ", ym, Money(40000))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if b.Category != "Groceries" {
			t.Errorf("Expected Category Groceries, got %q", b.Category)
		}
	})
}

func TestNewBudgetValidation(t *testing.T) {
	accountId := NewId()
	ym := YearMonth{Year: 2025, Month: 3}
	expectValidationError := func(t *testing.T, err error) {
		t.Helper()
		var ve ValidationError
		if !errors.As(err, &ve) {
			t.Fatalf("expected ValidationError, got %v", err)
		}
	}

	t.Run("rejects an empty category", func(t *testing.T) {
		_, err := NewBudget(accountId, "   ", ym, Money(40000))
		expectValidationError(t, err)
	})

	t.Run("rejects a category longer than 64 characters", func(t *testing.T) {
		_, err := NewBudget(accountId, strings.Repeat("a", 65), ym, Money(40000))
		expectValidationError(t, err)
	})

	t.Run("rejects a negative amount", func(t *testing.T) {
		_, err := NewBudget(accountId, "Groceries", ym, Money(-1))
		expectValidationError(t, err)
	})

	t.Run("accepts a zero amount", func(t *testing.T) {
		if _, err := NewBudget(accountId, "Groceries", ym, Money(0)); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
