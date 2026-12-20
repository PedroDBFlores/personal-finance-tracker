package rest

import (
	"context"
	"encoding/json"
	"go.uber.org/zap"
	"net/http"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
)

// Usecase interfaces the handlers depend on (satisfied by the usecase structs).

type budgetCreator interface {
	Execute(ctx context.Context, userId domain.Id, accountId domain.Id, dto dtos.CreateBudgetDto) (*domain.Id, error)
}

type budgetGetter interface {
	Execute(ctx context.Context, userId domain.Id, accountId, id domain.Id) (*dtos.BudgetDto, error)
}

type budgetLister interface {
	Execute(ctx context.Context, userId domain.Id, accountId domain.Id) ([]dtos.BudgetDto, error)
}

type budgetUpdater interface {
	Execute(ctx context.Context, userId domain.Id, accountId, id domain.Id, update domain.BudgetPatch) error
}

type budgetDeleter interface {
	Execute(ctx context.Context, userId domain.Id, accountId, id domain.Id) error
}

// --- JSON wire types ---

type createBudgetRequest struct {
	Category string `json:"category"`
	Year     int    `json:"year"`
	Month    int    `json:"month"`
	Amount   string `json:"amount"` // decimal string, e.g. "400.00"
}

type updateBudgetRequest struct {
	Category *string `json:"category"`
	Year     *int    `json:"year"`
	Month    *int    `json:"month"`
	Amount   *string `json:"amount"`
}

type budgetResponse struct {
	Id        string `json:"id"`
	AccountId string `json:"account_id"`
	Category  string `json:"category"`
	Year      int    `json:"year"`
	Month     int    `json:"month"`
	Amount    string `json:"amount"` // formatted decimal, e.g. "400.00"
}

func toBudgetResponse(b dtos.BudgetDto) budgetResponse {
	return budgetResponse{
		Id:        b.Id.String(),
		AccountId: b.AccountId.String(),
		Category:  b.Category,
		Year:      b.Month.Year,
		Month:     b.Month.Month,
		Amount:    b.Amount.String(),
	}
}

// --- handler ---

type BudgetHandler struct {
	create budgetCreator
	get    budgetGetter
	list   budgetLister
	update budgetUpdater
	del    budgetDeleter
	logger *zap.Logger
}

func NewBudgetHandler(create budgetCreator, get budgetGetter, list budgetLister, update budgetUpdater, del budgetDeleter, logger *zap.Logger) *BudgetHandler {
	return &BudgetHandler{create, get, list, update, del, logger}
}

// Register mounts the budget routes under prefix (e.g. "/accounts/{accountId}/budgets").
func (h *BudgetHandler) Register(mux *http.ServeMux, prefix string) {
	mux.HandleFunc("POST "+prefix, h.Create)
	mux.HandleFunc("GET "+prefix, h.List)
	mux.HandleFunc("GET "+prefix+"/{budgetId}", h.Get)
	mux.HandleFunc("PATCH "+prefix+"/{budgetId}", h.Update)
	mux.HandleFunc("DELETE "+prefix+"/{budgetId}", h.Delete)
}

func (h *BudgetHandler) Create(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	var req createBudgetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Category == "" {
		writeError(w, http.StatusBadRequest, "category is required")
		return
	}
	if req.Month < 1 || req.Month > 12 {
		writeError(w, http.StatusBadRequest, "invalid month parameter: must be between 1 and 12")
		return
	}
	amount, err := domain.ParseMoney(req.Amount)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	dto := dtos.NewCreateBudgetDto(req.Category, req.Year, req.Month, amount)
	id, err := h.create.Execute(r.Context(), userId, accountId, dto)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	b, err := domain.NewBudget(accountId, req.Category, domain.YearMonth{Year: req.Year, Month: req.Month}, amount)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	b.Id = *id
	writeJSON(w, http.StatusCreated, toBudgetResponse(dtos.NewBudgetDto(b)))
}

func (h *BudgetHandler) Get(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	id, ok := parseIdParam(w, r, "budgetId")
	if !ok {
		return
	}
	b, err := h.get.Execute(r.Context(), userId, accountId, id)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toBudgetResponse(*b))
}

func (h *BudgetHandler) List(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	budgets, err := h.list.Execute(r.Context(), userId, accountId)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	resp := make([]budgetResponse, 0, len(budgets))
	for _, b := range budgets {
		resp = append(resp, toBudgetResponse(b))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *BudgetHandler) Update(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	id, ok := parseIdParam(w, r, "budgetId")
	if !ok {
		return
	}
	var req updateBudgetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	patch := domain.BudgetPatch{Category: req.Category}
	if req.Year != nil || req.Month != nil {
		if req.Year == nil || req.Month == nil {
			writeError(w, http.StatusBadRequest, "year and month must be provided together")
			return
		}
		if *req.Month < 1 || *req.Month > 12 {
			writeError(w, http.StatusBadRequest, "invalid month parameter: must be between 1 and 12")
			return
		}
		ym := domain.YearMonth{Year: *req.Year, Month: *req.Month}
		patch.Month = &ym
	}
	if req.Amount != nil {
		amount, err := domain.ParseMoney(*req.Amount)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		patch.Amount = &amount
	}
	if err := h.update.Execute(r.Context(), userId, accountId, id, patch); err != nil {
		writeUsecaseError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *BudgetHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	id, ok := parseIdParam(w, r, "budgetId")
	if !ok {
		return
	}
	if err := h.del.Execute(r.Context(), userId, accountId, id); err != nil {
		writeUsecaseError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
