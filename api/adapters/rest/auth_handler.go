package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
)

// Usecase interfaces the handler depends on (satisfied by the usecase structs).

type registerUserUseCase interface {
	Execute(ctx context.Context, dto dtos.RegisterUserDto) (*domain.Id, error)
}

type loginUserUseCase interface {
	Execute(ctx context.Context, dto dtos.LoginUserDto) (*domain.User, error)
}

// --- JSON wire types ---

type authRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerResponse struct {
	Id    string `json:"id"`
	Email string `json:"email"`
}

type loginResponse struct {
	Token string `json:"token"`
}

// --- handler ---

type AuthHandler struct {
	register  registerUserUseCase
	login     loginUserUseCase
	jwtSecret string
	logger    *zap.Logger
}

func NewAuthHandler(register registerUserUseCase, login loginUserUseCase, jwtSecret string, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{register, login, jwtSecret, logger}
}

// Register mounts the auth routes under the given prefix (e.g. "/auth").
func (h *AuthHandler) Register(mux *http.ServeMux, prefix string) {
	mux.HandleFunc("POST "+prefix+"/register", h.RegisterUser)
	mux.HandleFunc("POST "+prefix+"/login", h.Login)
}

func (h *AuthHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email and password are required")
		return
	}
	id, err := h.register.Execute(r.Context(), dtos.NewRegisterUserDto(req.Email, req.Password))
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, registerResponse{Id: id.String(), Email: req.Email})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email and password are required")
		return
	}
	found, err := h.login.Execute(r.Context(), dtos.NewLoginUserDto(req.Email, req.Password))
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	token, err := h.issueToken(*found)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, loginResponse{Token: token})
}

// issueToken signs a JWT (HS256) identifying the user, valid for 24 hours.
func (h *AuthHandler) issueToken(user domain.User) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   user.Id.String(),
		"email": user.Email,
		"iat":   now.Unix(),
		"exp":   now.Add(24 * time.Hour).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(h.jwtSecret))
}
