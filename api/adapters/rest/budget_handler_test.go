package rest_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/pedrodbflores/personal-finance-tracker/adapters/rest"
	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/budget"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/usecasesfakes"
	"github.com/stretchr/testify/require"
)

// newBudgetRouter builds the budget routes with real usecases backed by fake ports.
func newBudgetRouter(creator *usecasesfakes.FakeBudgetCreator, getter *usecasesfakes.FakeBudgetGetter, lister *usecasesfakes.FakeBudgetLister, updater *usecasesfakes.FakeBudgetUpdater, deleter *usecasesfakes.FakeBudgetDeleter) http.Handler {
	logger := testLogger()
	createUC := budget.NewCreateBudgetUseCase(creator, logger)
	getUC := budget.NewGetBudgetUseCase(getter, logger)
	listUC := budget.NewListBudgetsUseCase(lister, logger)
	updateUC := budget.NewUpdateBudgetUseCase(updater, logger)
	deleteUC := budget.NewDeleteBudgetUseCase(deleter, logger)
	h := rest.NewBudgetHandler(&createUC, &getUC, &listUC, &updateUC, &deleteUC, logger)
	mux := http.NewServeMux()
	h.Register(mux, "/accounts/{accountId}/budgets")
	return mux
}

func sampleBudget(t *testing.T, accountId domain.Id) domain.Budget {
	t.Helper()
	b, err := domain.NewBudget(accountId, "Groceries", domain.YearMonth{Year: 2025, Month: 3}, domain.Money(40000))
	require.NoError(t, err)
	b.Id = 1
	return b
}

func TestBudgetHandlerCreate(t *testing.T) {
	t.Run("creates a budget under an account", func(t *testing.T) {
		creator := &usecasesfakes.FakeBudgetCreator{}
		id := domain.Id(9)
		creator.CreateReturns(&id, nil)
		r := newBudgetRouter(creator, nil, nil, nil, nil)

		rec := doRequest(t, r, http.MethodPost, "/accounts/2/budgets", map[string]any{
			"category": "Groceries", "year": 2025, "month": 3, "amount": "400.00",
		})

		require.Equal(t, http.StatusCreated, rec.Code)
		_, _, calledAccountId, modelBudget := creator.CreateArgsForCall(0)
		require.Equal(t, domain.Id(2), calledAccountId)
		require.Equal(t, "Groceries", modelBudget.Category)
		require.Equal(t, domain.YearMonth{Year: 2025, Month: 3}, modelBudget.Month)
		require.Equal(t, domain.Money(40000), modelBudget.Amount)

		var resp map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Equal(t, "9", resp["id"])
		require.Equal(t, "2", resp["account_id"])
		require.Equal(t, "Groceries", resp["category"])
		require.Equal(t, float64(2025), resp["year"])
		require.Equal(t, float64(3), resp["month"])
		require.Equal(t, "400.00", resp["amount"])
	})

	t.Run("returns 400 on invalid amount", func(t *testing.T) {
		creator := &usecasesfakes.FakeBudgetCreator{}
		r := newBudgetRouter(creator, nil, nil, nil, nil)

		rec := doRequest(t, r, http.MethodPost, "/accounts/2/budgets", map[string]any{
			"category": "Groceries", "year": 2025, "month": 3, "amount": "abc",
		})
		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Equal(t, 0, creator.CreateCallCount())
	})

	t.Run("returns 400 when category is missing", func(t *testing.T) {
		creator := &usecasesfakes.FakeBudgetCreator{}
		r := newBudgetRouter(creator, nil, nil, nil, nil)

		rec := doRequest(t, r, http.MethodPost, "/accounts/2/budgets", map[string]any{
			"category": "", "year": 2025, "month": 3, "amount": "400.00",
		})
		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Equal(t, 0, creator.CreateCallCount())
	})

	t.Run("returns 400 on invalid month", func(t *testing.T) {
		creator := &usecasesfakes.FakeBudgetCreator{}
		r := newBudgetRouter(creator, nil, nil, nil, nil)

		rec := doRequest(t, r, http.MethodPost, "/accounts/2/budgets", map[string]any{
			"category": "Groceries", "year": 2025, "month": 13, "amount": "400.00",
		})
		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Equal(t, 0, creator.CreateCallCount())
	})
}

func TestBudgetHandlerGet(t *testing.T) {
	t.Run("returns the budget", func(t *testing.T) {
		getter := &usecasesfakes.FakeBudgetGetter{}
		b := sampleBudget(t, 2)
		getter.GetReturns(&b, nil)
		r := newBudgetRouter(nil, getter, nil, nil, nil)

		rec := doRequest(t, r, http.MethodGet, "/accounts/2/budgets/1", nil)

		require.Equal(t, http.StatusOK, rec.Code)
		_, _, calledAccountId, calledId := getter.GetArgsForCall(0)
		require.Equal(t, domain.Id(2), calledAccountId)
		require.Equal(t, domain.Id(1), calledId)
		var resp map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Equal(t, "Groceries", resp["category"])
		require.Equal(t, "400.00", resp["amount"])
	})

	t.Run("returns 404 when not found", func(t *testing.T) {
		getter := &usecasesfakes.FakeBudgetGetter{}
		getter.GetReturns(nil, app_errors.NewResourceNotFoundError("Budget", "7"))
		r := newBudgetRouter(nil, getter, nil, nil, nil)

		rec := doRequest(t, r, http.MethodGet, "/accounts/2/budgets/7", nil)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestBudgetHandlerList(t *testing.T) {
	t.Run("lists the budgets of an account", func(t *testing.T) {
		lister := &usecasesfakes.FakeBudgetLister{}
		b := sampleBudget(t, 2)
		lister.ListReturns([]domain.Budget{b}, nil)
		r := newBudgetRouter(nil, nil, lister, nil, nil)

		rec := doRequest(t, r, http.MethodGet, "/accounts/2/budgets", nil)

		require.Equal(t, http.StatusOK, rec.Code)
		_, _, calledAccountId := lister.ListArgsForCall(0)
		require.Equal(t, domain.Id(2), calledAccountId)
		var resp []map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		require.Len(t, resp, 1)
		require.Equal(t, "Groceries", resp[0]["category"])
		require.Equal(t, "400.00", resp[0]["amount"])
	})
}

func TestBudgetHandlerUpdate(t *testing.T) {
	t.Run("applies a partial update", func(t *testing.T) {
		updater := &usecasesfakes.FakeBudgetUpdater{}
		updater.UpdateReturns(nil)
		r := newBudgetRouter(nil, nil, nil, updater, nil)

		rec := doRequest(t, r, http.MethodPatch, "/accounts/2/budgets/1", map[string]any{"amount": "500.00"})

		require.Equal(t, http.StatusNoContent, rec.Code)
		_, _, calledAccountId, calledId, patch := updater.UpdateArgsForCall(0)
		require.Equal(t, domain.Id(2), calledAccountId)
		require.Equal(t, domain.Id(1), calledId)
		require.NotNil(t, patch.Amount)
		require.Equal(t, domain.Money(50000), *patch.Amount)
		require.Nil(t, patch.Category)
		require.Nil(t, patch.Month)
	})

	t.Run("applies a month update", func(t *testing.T) {
		updater := &usecasesfakes.FakeBudgetUpdater{}
		updater.UpdateReturns(nil)
		r := newBudgetRouter(nil, nil, nil, updater, nil)

		rec := doRequest(t, r, http.MethodPatch, "/accounts/2/budgets/1", map[string]any{"year": 2025, "month": 4})

		require.Equal(t, http.StatusNoContent, rec.Code)
		_, _, _, _, patch := updater.UpdateArgsForCall(0)
		require.NotNil(t, patch.Month)
		require.Equal(t, domain.YearMonth{Year: 2025, Month: 4}, *patch.Month)
	})

	t.Run("returns 400 on invalid month", func(t *testing.T) {
		updater := &usecasesfakes.FakeBudgetUpdater{}
		r := newBudgetRouter(nil, nil, nil, updater, nil)

		rec := doRequest(t, r, http.MethodPatch, "/accounts/2/budgets/1", map[string]any{"month": 13})
		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Equal(t, 0, updater.UpdateCallCount())
	})
}

func TestBudgetHandlerDelete(t *testing.T) {
	t.Run("deletes a budget", func(t *testing.T) {
		deleter := &usecasesfakes.FakeBudgetDeleter{}
		deleter.DeleteReturns(nil)
		r := newBudgetRouter(nil, nil, nil, nil, deleter)

		rec := doRequest(t, r, http.MethodDelete, "/accounts/2/budgets/1", nil)

		require.Equal(t, http.StatusNoContent, rec.Code)
		_, _, calledAccountId, calledId := deleter.DeleteArgsForCall(0)
		require.Equal(t, domain.Id(2), calledAccountId)
		require.Equal(t, domain.Id(1), calledId)
	})

	t.Run("returns 404 when not found", func(t *testing.T) {
		deleter := &usecasesfakes.FakeBudgetDeleter{}
		deleter.DeleteReturns(app_errors.NewResourceNotFoundError("Budget", "7"))
		r := newBudgetRouter(nil, nil, nil, nil, deleter)

		rec := doRequest(t, r, http.MethodDelete, "/accounts/2/budgets/7", nil)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}
