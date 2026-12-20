package rest_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pedrodbflores/personal-finance-tracker/adapters/rest"
	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/usecasesfakes"
	"github.com/pedrodbflores/personal-finance-tracker/usecases/user"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

const testJWTSecret = "test-secret"

// newAuthRouter builds the auth routes with real usecases backed by fake ports.
func newAuthRouter(creator *usecasesfakes.FakeUserCreator, getter *usecasesfakes.FakeUserByEmailGetter) http.Handler {
	logger := testLogger()
	registerUC := user.NewRegisterUserUseCase(creator, getter, logger)
	loginUC := user.NewLoginUserUseCase(getter, logger)
	h := rest.NewAuthHandler(&registerUC, &loginUC, testJWTSecret, logger)
	mux := http.NewServeMux()
	h.Register(mux, "/auth")
	return mux
}

func TestAuthHandlerRegister(t *testing.T) {
	t.Run("registers a user and returns 201", func(t *testing.T) {
		creator := &usecasesfakes.FakeUserCreator{}
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		getter.GetByEmailReturns(nil, app_errors.NewResourceNotFoundError("User", "pedro@example.com"))
		id := domain.Id(5)
		creator.CreateReturns(&id, nil)
		r := newAuthRouter(creator, getter)

		rec := doRequest(t, r, http.MethodPost, "/auth/register", map[string]string{
			"email": "pedro@example.com", "password": "secret-password",
		})

		require.Equal(t, http.StatusCreated, rec.Code)
		var body map[string]string
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		require.Equal(t, "5", body["id"])
		require.Equal(t, "pedro@example.com", body["email"])

		require.Equal(t, 1, creator.CreateCallCount())
		_, created := creator.CreateArgsForCall(0)
		require.Equal(t, "pedro@example.com", created.Email)
		require.NoError(t, bcrypt.CompareHashAndPassword([]byte(created.PasswordHash), []byte("secret-password")))
	})

	t.Run("returns 409 when the email is already registered", func(t *testing.T) {
		creator := &usecasesfakes.FakeUserCreator{}
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		existing := domain.User{Id: 1, Email: "pedro@example.com", PasswordHash: "hash", CreatedAt: time.Now()}
		getter.GetByEmailReturns(&existing, nil)
		r := newAuthRouter(creator, getter)

		rec := doRequest(t, r, http.MethodPost, "/auth/register", map[string]string{
			"email": "pedro@example.com", "password": "secret-password",
		})

		require.Equal(t, http.StatusConflict, rec.Code)
		require.Equal(t, 0, creator.CreateCallCount())
	})

	t.Run("returns 400 on an invalid body", func(t *testing.T) {
		r := newAuthRouter(&usecasesfakes.FakeUserCreator{}, &usecasesfakes.FakeUserByEmailGetter{})

		rec := doRequest(t, r, http.MethodPost, "/auth/register", map[string]string{
			"email": "pedro@example.com",
		})

		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestAuthHandlerLogin(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret-password"), bcrypt.DefaultCost)
	require.NoError(t, err)
	stored := domain.User{Id: 7, Email: "pedro@example.com", PasswordHash: string(hash), CreatedAt: time.Now()}

	t.Run("returns a JWT on valid credentials", func(t *testing.T) {
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		getter.GetByEmailReturns(&stored, nil)
		r := newAuthRouter(&usecasesfakes.FakeUserCreator{}, getter)

		rec := doRequest(t, r, http.MethodPost, "/auth/login", map[string]string{
			"email": "pedro@example.com", "password": "secret-password",
		})

		require.Equal(t, http.StatusOK, rec.Code)
		var body map[string]string
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		require.NotEmpty(t, body["token"])

		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(body["token"], claims, func(t *jwt.Token) (any, error) {
			return []byte(testJWTSecret), nil
		})
		require.NoError(t, err)
		require.True(t, token.Valid)
		require.Equal(t, "7", claims["sub"])
		require.Equal(t, "pedro@example.com", claims["email"])
	})

	t.Run("returns 401 on a wrong password", func(t *testing.T) {
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		getter.GetByEmailReturns(&stored, nil)
		r := newAuthRouter(&usecasesfakes.FakeUserCreator{}, getter)

		rec := doRequest(t, r, http.MethodPost, "/auth/login", map[string]string{
			"email": "pedro@example.com", "password": "wrong-password",
		})

		require.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("returns 401 on an unknown email", func(t *testing.T) {
		getter := &usecasesfakes.FakeUserByEmailGetter{}
		getter.GetByEmailReturns(nil, app_errors.NewResourceNotFoundError("User", "ghost@example.com"))
		r := newAuthRouter(&usecasesfakes.FakeUserCreator{}, getter)

		rec := doRequest(t, r, http.MethodPost, "/auth/login", map[string]string{
			"email": "ghost@example.com", "password": "secret-password",
		})

		require.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("returns 400 on an invalid body", func(t *testing.T) {
		r := newAuthRouter(&usecasesfakes.FakeUserCreator{}, &usecasesfakes.FakeUserByEmailGetter{})

		rec := doRequest(t, r, http.MethodPost, "/auth/login", map[string]string{
			"email": "pedro@example.com",
		})

		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
