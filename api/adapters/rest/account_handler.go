package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
)

// Usecase interfaces the handlers depend on (satisfied by the usecase structs).

type accountCreator interface {
	Execute(ctx context.Context, userId domain.Id, dto dtos.CreateAccountDto) (*domain.Id, error)
}

type accountGetter interface {
	Execute(ctx context.Context, userId domain.Id, id domain.Id) (*dtos.AccountDto, error)
}

type accountLister interface {
	Execute(ctx context.Context, userId domain.Id) ([]dtos.AccountDto, error)
}

type accountUpdater interface {
	Execute(ctx context.Context, userId domain.Id, id domain.Id, update domain.AccountPatch) error
}

type accountDeleter interface {
	Execute(ctx context.Context, userId domain.Id, id domain.Id) error
}

type accountBalanceGetter interface {
	Execute(ctx context.Context, userId domain.Id, id domain.Id) (*dtos.AccountBalanceDto, error)
}

// --- JSON wire types ---

type createAccountRequest struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Currency string `json:"currency"`
}

type updateAccountRequest struct {
	Name     *string `json:"name"`
	Type     *string `json:"type"`
	Currency *string `json:"currency"`
}

type accountResponse struct {
	Id        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}

func toAccountResponse(a dtos.AccountDto) accountResponse {
	return accountResponse{
		Id:        a.Id.String(),
		Name:      a.Name,
		Type:      string(a.Type),
		Currency:  string(a.Currency),
		CreatedAt: a.CreatedAt,
	}
}

type accountBalanceResponse struct {
	AccountId          string `json:"account_id"`
	Currency           string `json:"currency"`
	MovementsBalance   string `json:"movements_balance"`
	InvestmentsBalance string `json:"investments_balance"`
	TotalBalance       string `json:"total_balance"`
}

func toAccountBalanceResponse(b dtos.AccountBalanceDto) accountBalanceResponse {
	return accountBalanceResponse{
		AccountId:          b.AccountId.String(),
		Currency:           string(b.Currency),
		MovementsBalance:   b.MovementsBalance.String(),
		InvestmentsBalance: b.InvestmentsBalance.String(),
		TotalBalance:       b.TotalBalance.String(),
	}
}

// --- handler ---

type AccountHandler struct {
	create  accountCreator
	get     accountGetter
	list    accountLister
	update  accountUpdater
	del     accountDeleter
	balance accountBalanceGetter
	logger  *zap.Logger
}

func NewAccountHandler(create accountCreator, get accountGetter, list accountLister, update accountUpdater, del accountDeleter, balance accountBalanceGetter, logger *zap.Logger) *AccountHandler {
	return &AccountHandler{create, get, list, update, del, balance, logger}
}

// Register mounts the account routes under the given prefix (e.g. "/accounts")
// on a stdlib ServeMux, using method + path patterns.
func (h *AccountHandler) Register(mux *http.ServeMux, prefix string) {
	mux.HandleFunc("POST "+prefix, h.Create)
	mux.HandleFunc("GET "+prefix, h.List)
	mux.HandleFunc("GET "+prefix+"/{id}", h.Get)
	mux.HandleFunc("GET "+prefix+"/{id}/balance", h.Balance)
	mux.HandleFunc("PATCH "+prefix+"/{id}", h.Update)
	mux.HandleFunc("DELETE "+prefix+"/{id}", h.Delete)
}

func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	var req createAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	dto := dtos.NewCreateAccountDto(req.Name, domain.AccountType(req.Type), domain.Currency(req.Currency), time.Now())
	id, err := h.create.Execute(r.Context(), userId, dto)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	acc, err := domain.NewAccount(*id, userId, req.Name, domain.AccountType(req.Type), domain.Currency(req.Currency), dto.CreatedAt)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toAccountResponse(dtos.NewAccountDto(acc)))
}

func (h *AccountHandler) Get(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	id, ok := parseIdParam(w, r, "id")
	if !ok {
		return
	}
	acc, err := h.get.Execute(r.Context(), userId, id)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toAccountResponse(*acc))
}

func (h *AccountHandler) Balance(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	id, ok := parseIdParam(w, r, "id")
	if !ok {
		return
	}
	balance, err := h.balance.Execute(r.Context(), userId, id)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toAccountBalanceResponse(*balance))
}

func (h *AccountHandler) List(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accounts, err := h.list.Execute(r.Context(), userId)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	resp := make([]accountResponse, 0, len(accounts))
	for _, a := range accounts {
		resp = append(resp, toAccountResponse(a))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *AccountHandler) Update(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	id, ok := parseIdParam(w, r, "id")
	if !ok {
		return
	}
	var req updateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	patch := domain.AccountPatch{
		Name:     req.Name,
		Currency: (*domain.Currency)(req.Currency),
	}
	if req.Type != nil {
		t := domain.AccountType(*req.Type)
		patch.Type = &t
	}
	if err := h.update.Execute(r.Context(), userId, id, patch); err != nil {
		writeUsecaseError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AccountHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	id, ok := parseIdParam(w, r, "id")
	if !ok {
		return
	}
	if err := h.del.Execute(r.Context(), userId, id); err != nil {
		writeUsecaseError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- shared helpers ---

func parseIdParam(w http.ResponseWriter, r *http.Request, name string) (domain.Id, bool) {
	raw := r.PathValue(name)
	n, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid "+name+" parameter")
		return 0, false
	}
	return domain.Id(n), true
}

func parseIntParam(w http.ResponseWriter, r *http.Request, name string) (int, bool) {
	raw := r.PathValue(name)
	n, err := strconv.Atoi(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid "+name+" parameter")
		return 0, false
	}
	return n, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeUsecaseError(w http.ResponseWriter, err error) {
	if notFound, ok := errors.AsType[app_errors.ResourceNotFoundError](err); ok {
		writeError(w, http.StatusNotFound, notFound.Error())
		return
	}
	if validation, ok := errors.AsType[domain.ValidationError](err); ok {
		writeError(w, http.StatusBadRequest, validation.Error())
		return
	}
	if duplicate, ok := errors.AsType[app_errors.EmailAlreadyRegisteredError](err); ok {
		writeError(w, http.StatusConflict, duplicate.Error())
		return
	}
	if credentials, ok := errors.AsType[app_errors.InvalidCredentialsError](err); ok {
		writeError(w, http.StatusUnauthorized, credentials.Error())
		return
	}
	writeError(w, http.StatusInternalServerError, err.Error())
}
