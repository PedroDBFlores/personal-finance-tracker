package rest

import (
	"context"
	"net/http"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
)

// ctxKey is the type of the context keys used by the auth middleware.
type ctxKey string

const userIdCtxKey ctxKey = "userId"

// ContextWithUserId returns a context carrying the authenticated user id.
// The auth middleware sets it; handlers read it with requireUserId.
func ContextWithUserId(ctx context.Context, userId domain.Id) context.Context {
	return context.WithValue(ctx, userIdCtxKey, userId)
}

// UserIdFromContext extracts the authenticated user id from the context.
func UserIdFromContext(ctx context.Context) (domain.Id, bool) {
	userId, ok := ctx.Value(userIdCtxKey).(domain.Id)
	return userId, ok
}

// requireUserId extracts the authenticated user id or writes a 401 response.
func requireUserId(w http.ResponseWriter, r *http.Request) (domain.Id, bool) {
	userId, ok := UserIdFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return 0, false
	}
	return userId, true
}
