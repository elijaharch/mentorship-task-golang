package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/domain"
)

type Service interface {
	Create(ctx context.Context, input domain.Input) (domain.Calculation, error)
	List(ctx context.Context, opts domain.ListOptions) ([]domain.Calculation, error)
	Get(ctx context.Context, id int64) (domain.Calculation, error)
	Update(ctx context.Context, id int64, input domain.Input) (domain.Calculation, error)
	Delete(ctx context.Context, id int64) error
}

type Handler struct {
	svc    Service
	logger *slog.Logger
}

func New(svc Service, logger *slog.Logger) *Handler {
	return &Handler{
		svc:    svc,
		logger: logger,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	input, ok := h.readInput(w, r)
	if !ok {
		return
	}

	calc, err := h.svc.Create(r.Context(), input)
	if err != nil {
		h.writeServiceError(w, r, "create calculation", err)
		return
	}

	if err := writeJSON(w, http.StatusCreated, newCalculationResponse(calc)); err != nil {
		h.logger.ErrorContext(
			r.Context(),
			"write create calculation response",
			"err",
			err,
		)
	}
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	reqID, err := parseID(r, "id")
	if err != nil {
		h.writeError(w, r, http.StatusBadRequest, "invalid_id", "invalid calculation id")
		return
	}

	calc, err := h.svc.Get(r.Context(), reqID)
	if err != nil {
		h.writeServiceError(w, r, "get calculation", err)
		return
	}

	if err := writeJSON(w, http.StatusOK, newCalculationResponse(calc)); err != nil {
		h.logger.ErrorContext(
			r.Context(),
			"write get calculation response",
			"err",
			err,
		)
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	reqID, err := parseID(r, "id")
	if err != nil {
		h.writeError(w, r, http.StatusBadRequest, "invalid_id", "invalid calculation id")
		return
	}

	input, ok := h.readInput(w, r)
	if !ok {
		return
	}

	calc, err := h.svc.Update(r.Context(), reqID, input)
	if err != nil {
		h.writeServiceError(w, r, "update calculation", err)
		return
	}

	if err := writeJSON(w, http.StatusOK, newCalculationResponse(calc)); err != nil {
		h.logger.ErrorContext(
			r.Context(),
			"write update calculation response",
			"err",
			err,
		)
	}
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	reqID, err := parseID(r, "id")
	if err != nil {
		h.writeError(w, r, http.StatusBadRequest, "invalid_id", "invalid calculation id")
		return
	}

	err = h.svc.Delete(r.Context(), reqID)
	if err != nil {
		h.writeServiceError(w, r, "delete calculation", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseID(r *http.Request, key string) (int64, error) {
	raw := r.PathValue(key)
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 {
		return 0, errors.New("invalid id")
	}
	return n, nil
}

func (h *Handler) readInput(w http.ResponseWriter, r *http.Request) (domain.Input, bool) {
	var req calculationRequest
	if err := decodeJSON(w, r, &req); err != nil || req.A == nil || req.B == nil {
		h.writeError(w, r, http.StatusBadRequest, "invalid_body", "invalid request body")
		return domain.Input{}, false
	}
	return req.toInput(), true
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	opts := domain.ListOptions{Limit: 20}
	if query.Has("limit") {
		limit, err := strconv.ParseInt(query.Get("limit"), 10, 32)
		if err != nil || limit <= 0 || limit > domain.MaxListLimit {
			h.writeError(w, r, http.StatusBadRequest, "invalid_limit", "invalid limit")
			return
		}
		opts.Limit = int32(limit)
	}
	if query.Has("offset") {
		offset, err := strconv.ParseInt(query.Get("offset"), 10, 32)
		if err != nil || offset < 0 {
			h.writeError(w, r, http.StatusBadRequest, "invalid_offset", "invalid offset")
			return
		}
		opts.Offset = int32(offset)
	}

	items, err := h.svc.List(r.Context(), opts)
	if err != nil {
		h.writeServiceError(w, r, "list calculations", err)
		return
	}
	if err := writeJSON(w, http.StatusOK, newListResponse(items, opts)); err != nil {
		h.logger.ErrorContext(r.Context(), "write list calculations response", "err", err)
	}
}
