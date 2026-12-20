package rest

import (
	"context"
	"encoding/json"
	"go.uber.org/zap"
	"net/http"
	"time"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
)

// Usecase interfaces the handlers depend on (satisfied by the usecase structs).

type movementCreator interface {
	Execute(ctx context.Context, userId domain.Id, accountId domain.Id, dto dtos.CreateMovementDto) (*domain.Id, error)
}

type movementGetter interface {
	Execute(ctx context.Context, userId domain.Id, accountId, id domain.Id) (*dtos.MovementDto, error)
}

type movementLister interface {
	Execute(ctx context.Context, userId domain.Id, accountId domain.Id) ([]dtos.MovementDto, error)
}

type movementMonthLister interface {
	Execute(ctx context.Context, userId domain.Id, accountId domain.Id) ([]dtos.MovementMonthDto, error)
}

type movementByMonthLister interface {
	Execute(ctx context.Context, userId domain.Id, accountId domain.Id, year, month int) ([]dtos.MovementDto, error)
}

type movementUpdater interface {
	Execute(ctx context.Context, userId domain.Id, accountId, id domain.Id, update domain.MovementPatch) error
}

type movementDeleter interface {
	Execute(ctx context.Context, userId domain.Id, accountId, id domain.Id) error
}

// --- JSON wire types ---

type createMovementRequest struct {
	Description string `json:"description"`
	Value       string `json:"value"` // decimal string, e.g. "25.99"
	Type        string `json:"type"`
	Category    string `json:"category"`
}

type updateMovementRequest struct {
	Description *string `json:"description"`
	Value       *string `json:"value"`
	Type        *string `json:"type"`
	Category    *string `json:"category"`
}

type movementResponse struct {
	Id          string    `json:"id"`
	AccountId   string    `json:"account_id"`
	Description string    `json:"description"`
	Value       string    `json:"value"` // formatted decimal, e.g. "25.99"
	Type        string    `json:"type"`
	Date        time.Time `json:"date"`
	Category    string    `json:"category"`
}

func toMovementResponse(m dtos.MovementDto) movementResponse {
	return movementResponse{
		Id:          m.Id.String(),
		AccountId:   m.AccountId.String(),
		Description: m.Description,
		Value:       m.Value.String(),
		Type:        string(m.Type),
		Date:        m.Date,
		Category:    m.Category,
	}
}

type movementMonthResponse struct {
	Year  int `json:"year"`
	Month int `json:"month"`
}

// --- handler ---

type MovementHandler struct {
	create  movementCreator
	get     movementGetter
	list    movementLister
	months  movementMonthLister
	byMonth movementByMonthLister
	update  movementUpdater
	del     movementDeleter
	logger  *zap.Logger
}

func NewMovementHandler(create movementCreator, get movementGetter, list movementLister, months movementMonthLister, byMonth movementByMonthLister, update movementUpdater, del movementDeleter, logger *zap.Logger) *MovementHandler {
	return &MovementHandler{create, get, list, months, byMonth, update, del, logger}
}

// Register mounts the movement routes under prefix (e.g. "/accounts/{accountId}/movements").
func (h *MovementHandler) Register(mux *http.ServeMux, prefix string) {
	mux.HandleFunc("POST "+prefix, h.Create)
	mux.HandleFunc("GET "+prefix, h.List)
	mux.HandleFunc("GET "+prefix+"/months", h.ListMonths)
	mux.HandleFunc("GET "+prefix+"/by-month/{year}/{month}", h.ListByMonth)
	mux.HandleFunc("GET "+prefix+"/{movementId}", h.Get)
	mux.HandleFunc("PATCH "+prefix+"/{movementId}", h.Update)
	mux.HandleFunc("DELETE "+prefix+"/{movementId}", h.Delete)
}

func (h *MovementHandler) Create(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	var req createMovementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Description == "" {
		writeError(w, http.StatusBadRequest, "description is required")
		return
	}
	value, err := domain.ParseMoney(req.Value)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	dto := dtos.NewCreateMovementDto(req.Description, value, domain.MovementType(req.Type), time.Now(), req.Category)
	id, err := h.create.Execute(r.Context(), userId, accountId, dto)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	mov, err := domain.NewMovement(accountId, req.Description, value, domain.MovementType(req.Type), dto.Date, req.Category)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	mov.Id = *id
	writeJSON(w, http.StatusCreated, toMovementResponse(dtos.NewMovementDto(mov)))
}

func (h *MovementHandler) Get(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	id, ok := parseIdParam(w, r, "movementId")
	if !ok {
		return
	}
	mov, err := h.get.Execute(r.Context(), userId, accountId, id)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMovementResponse(*mov))
}

func (h *MovementHandler) List(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	movements, err := h.list.Execute(r.Context(), userId, accountId)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	resp := make([]movementResponse, 0, len(movements))
	for _, m := range movements {
		resp = append(resp, toMovementResponse(m))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *MovementHandler) ListMonths(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	months, err := h.months.Execute(r.Context(), userId, accountId)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	resp := make([]movementMonthResponse, 0, len(months))
	for _, m := range months {
		resp = append(resp, movementMonthResponse{Year: m.Year, Month: m.Month})
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *MovementHandler) ListByMonth(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	year, ok := parseIntParam(w, r, "year")
	if !ok {
		return
	}
	month, ok := parseIntParam(w, r, "month")
	if !ok {
		return
	}
	if month < 1 || month > 12 {
		writeError(w, http.StatusBadRequest, "invalid month parameter: must be between 1 and 12")
		return
	}
	movements, err := h.byMonth.Execute(r.Context(), userId, accountId, year, month)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	resp := make([]movementResponse, 0, len(movements))
	for _, m := range movements {
		resp = append(resp, toMovementResponse(m))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *MovementHandler) Update(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	id, ok := parseIdParam(w, r, "movementId")
	if !ok {
		return
	}
	var req updateMovementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	patch := domain.MovementPatch{Description: req.Description}
	if req.Value != nil {
		value, err := domain.ParseMoney(*req.Value)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		patch.Value = &value
	}
	if req.Type != nil {
		t := domain.MovementType(*req.Type)
		patch.Type = &t
	}
	if req.Category != nil {
		patch.Category = req.Category
	}
	if err := h.update.Execute(r.Context(), userId, accountId, id, patch); err != nil {
		writeUsecaseError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *MovementHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userId, ok := requireUserId(w, r)
	if !ok {
		return
	}
	accountId, ok := parseIdParam(w, r, "accountId")
	if !ok {
		return
	}
	id, ok := parseIdParam(w, r, "movementId")
	if !ok {
		return
	}
	if err := h.del.Execute(r.Context(), userId, accountId, id); err != nil {
		writeUsecaseError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
