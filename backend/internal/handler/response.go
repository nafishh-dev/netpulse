package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type envelope struct {
	Data   any        `json:"data"`
	Meta   any        `json:"meta"`
	Errors []APIError `json:"errors"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	writeEnvelope(w, status, envelope{Data: data})
}

func writeNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func writeEnvelope(w http.ResponseWriter, status int, body envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write JSON response", "error", err)
	}
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	message := "Terjadi kesalahan pada server."

	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		status, code, message = http.StatusUnprocessableEntity, "invalid_input", "Data yang dikirim tidak valid."
	case errors.Is(err, domain.ErrUnauthorized):
		status, code, message = http.StatusUnauthorized, "unauthorized", "Autentikasi diperlukan."
	case errors.Is(err, domain.ErrInvalidCredentials):
		status, code, message = http.StatusUnauthorized, "unauthorized", "Email atau password tidak valid."
	case errors.Is(err, domain.ErrNotFound):
		status, code, message = http.StatusNotFound, "not_found", "Data tidak ditemukan."
	case errors.Is(err, domain.ErrConflict):
		status, code, message = http.StatusConflict, "conflict", "Data sudah digunakan."
	case errors.Is(err, domain.ErrScanInProgress):
		status, code, message = http.StatusConflict, "scan_in_progress", "Pemindaian monitor sedang berlangsung."
	case errors.Is(err, domain.ErrUnavailable):
		status, code, message = http.StatusServiceUnavailable, "service_unavailable", "Layanan sedang sibuk. Coba lagi nanti."
	case errors.Is(err, domain.ErrTimeout):
		status, code, message = http.StatusGatewayTimeout, "request_timeout", "Pemindaian belum selesai sebelum batas waktu."
	default:
		slog.Error("request failed", "error", err)
	}
	writeEnvelope(w, status, envelope{Errors: []APIError{{Code: code, Message: message}}})
}
