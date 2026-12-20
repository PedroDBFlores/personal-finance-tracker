package rest

import (
	"net/http"

	"github.com/rs/cors"
)

// NewRouter builds the full API router on a stdlib ServeMux: open auth routes
// plus the account routes and the nested movement, investment,
// investment-transaction and budget routes under /accounts/{accountId}/...,
// all behind the JWT auth middleware. Go 1.22+ method+path patterns carry the
// path params. CORS is open so the webapp dev server (e.g. :5173) can call the API.
func NewRouter(auth *AuthHandler, accounts *AccountHandler, movements *MovementHandler, investments *InvestmentHandler, transactions *InvestmentTransactionHandler, budgets *BudgetHandler, jwtSecret string) http.Handler {
	mux := http.NewServeMux()
	auth.Register(mux, "/auth")

	protected := http.NewServeMux()
	accounts.Register(protected, "/accounts")
	movements.Register(protected, "/accounts/{accountId}/movements")
	investments.Register(protected, "/accounts/{accountId}/investments")
	transactions.Register(protected, "/accounts/{accountId}/investments/{investmentId}/transactions")
	budgets.Register(protected, "/accounts/{accountId}/budgets")

	// the catch-all pattern is the least specific one, so the /auth routes
	// registered above keep matching first and everything else requires a JWT
	mux.Handle("/", AuthMiddleware(jwtSecret, protected))
	return cors.AllowAll().Handler(mux)
}
