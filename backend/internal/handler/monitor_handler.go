package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/nafishh-dev/netpulse/backend/internal/domain"
	"github.com/nafishh-dev/netpulse/backend/internal/middleware"
	"github.com/nafishh-dev/netpulse/backend/internal/service"
)

type monitorService interface {
	Create(context.Context, int64, service.MonitorInput) (domain.Monitor, error)
	List(context.Context, int64) (service.MonitorList, error)
	Get(context.Context, int64, int64) (domain.Monitor, error)
	Update(context.Context, int64, int64, service.MonitorInput) (domain.Monitor, error)
	Delete(context.Context, int64, int64) error
}

type MonitorHandler struct {
	service monitorService
}

type monitorRequest struct {
	Name            string `json:"name"`
	URL             string `json:"url"`
	IntervalSeconds int    `json:"interval_seconds"`
	IsActive        *bool  `json:"is_active"`
}

func NewMonitorHandler(service monitorService) *MonitorHandler {
	return &MonitorHandler{service: service}
}

func (h *MonitorHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, domain.ErrUnauthorized)
		return
	}
	result, err := h.service.List(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *MonitorHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := requestUserAndMonitorID(w, r)
	if !ok {
		return
	}
	monitor, err := h.service.Get(r.Context(), id, userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, monitor)
}

func (h *MonitorHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, domain.ErrUnauthorized)
		return
	}
	var request monitorRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	monitor, err := h.service.Create(r.Context(), userID, service.MonitorInput{
		Name: request.Name, URL: request.URL, IntervalSeconds: request.IntervalSeconds,
		IsActive: request.IsActive,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, monitor)
}

func (h *MonitorHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := requestUserAndMonitorID(w, r)
	if !ok {
		return
	}
	var request monitorRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	monitor, err := h.service.Update(r.Context(), id, userID, service.MonitorInput{
		Name: request.Name, URL: request.URL, IntervalSeconds: request.IntervalSeconds,
		IsActive: request.IsActive,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, monitor)
}

func (h *MonitorHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := requestUserAndMonitorID(w, r)
	if !ok {
		return
	}
	if err := h.service.Delete(r.Context(), id, userID); err != nil {
		writeError(w, err)
		return
	}
	writeNoContent(w)
}

func requestUserAndMonitorID(w http.ResponseWriter, r *http.Request) (int64, int64, bool) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, domain.ErrUnauthorized)
		return 0, 0, false
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, errors.Join(domain.ErrInvalidInput, errors.New("invalid monitor ID")))
		return 0, 0, false
	}
	return userID, id, true
}
