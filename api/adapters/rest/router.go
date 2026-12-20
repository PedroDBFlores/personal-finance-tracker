package rest

import (
	"net/http"

	"github.com/rs/cors"
)

// NewRouter builds the full API router on a stdlib ServeMux: auth routes plus
// account routes and the nested movement, investment, investment-transaction
// and budget routes under /accounts/{accountId}/... Go 1.22+ method+path
// patterns carry the path params. CORS is open so the webapp dev server
// (e.g. :5173) can call the API.
func NewRouter(auth *AuthHandler, accounts *AccountHandler, movements *MovementHandler, investments *InvestmentHandler, transactions *InvestmentTransactionHandler, budgets *BudgetHandler) http.Handler {
	mux := http.NewServeMux()
	auth.Register(mux, "/auth")
	accounts.Register(mux, "/accounts")
	movements.Register(mux, "/accounts/{accountId}/movements")
	investments.Register(mux, "/accounts/{accountId}/investments")
	transactions.Register(mux, "/accounts/{accountId}/investments/{investmentId}/transactions")
	budgets.Register(mux, "/accounts/{accountId}/budgets")
	return cors.AllowAll().Handler(mux)
}
