package rest_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pedrodbflores/personal-finance-tracker/adapters/rest"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/stretchr/testify/require"
)

// signTestToken builds a HS256 JWT like the auth handler issues at login.
func signTestToken(t *testing.T, secret string, subject string, expiresAt time.Time) string {
	t.Helper()
	claims := jwt.MapClaims{"sub": subject, "exp": expiresAt.Unix()}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	require.NoError(t, err)
	return token
}

// probeHandler records whether it was reached and which user id it saw.
type probeHandler struct {
	reached bool
	userId  domain.Id
}

func (p *probeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.reached = true
	p.userId, _ = rest.UserIdFromContext(r.Context())
	w.WriteHeader(http.StatusOK)
}

func TestAuthMiddleware(t *testing.T) {
	const secret = "middleware-secret"

	newProbe := func() (*probeHandler, http.Handler) {
		probe := &probeHandler{}
		return probe, rest.AuthMiddleware(secret, probe)
	}

	do := func(handler http.Handler, authHeader string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/accounts", nil)
		if authHeader != "" {
			req.Header.Set("Authorization", authHeader)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	t.Run("returns 401 without an Authorization header", func(t *testing.T) {
		probe, handler := newProbe()
		rec := do(handler, "")
		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.False(t, probe.reached)
	})

	t.Run("returns 401 with a malformed Authorization header", func(t *testing.T) {
		probe, handler := newProbe()
		rec := do(handler, "Token abc123")
		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.False(t, probe.reached)
	})

	t.Run("returns 401 with a token signed by another secret", func(t *testing.T) {
		probe, handler := newProbe()
		token := signTestToken(t, "other-secret", "1", time.Now().Add(time.Hour))
		rec := do(handler, "Bearer "+token)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.False(t, probe.reached)
	})

	t.Run("returns 401 with an expired token", func(t *testing.T) {
		probe, handler := newProbe()
		token := signTestToken(t, secret, "1", time.Now().Add(-time.Hour))
		rec := do(handler, "Bearer "+token)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.False(t, probe.reached)
	})

	t.Run("returns 401 with a token signed with another algorithm", func(t *testing.T) {
		probe, handler := newProbe()
		claims := jwt.MapClaims{"sub": "1", "exp": time.Now().Add(time.Hour).Unix()}
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS384, claims).SignedString([]byte(secret))
		require.NoError(t, err)
		rec := do(handler, "Bearer "+token)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
		require.False(t, probe.reached)
	})

	t.Run("carries the user id to the next handler on a valid token", func(t *testing.T) {
		probe, handler := newProbe()
		token := signTestToken(t, secret, "42", time.Now().Add(time.Hour))
		rec := do(handler, "Bearer "+token)
		require.Equal(t, http.StatusOK, rec.Code)
		require.True(t, probe.reached)
		require.Equal(t, domain.Id(42), probe.userId)
	})
}
