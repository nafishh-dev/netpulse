package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

func TestDecodeJSONRejectsOversizedAndTrailingPayloads(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "oversized body", body: `{"value":"` + strings.Repeat("x", 1<<20) + `"}`},
		{name: "multiple values", body: `{"value":"one"} {"value":"two"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body))
			response := httptest.NewRecorder()
			var destination struct {
				Value string `json:"value"`
			}
			if err := decodeJSON(response, request, &destination); err == nil {
				t.Fatal("decodeJSON() accepted invalid request body")
			}
		})
	}
}

func TestWriteErrorMapsDomainStatuses(t *testing.T) {
	for _, test := range []struct {
		err        error
		wantStatus int
	}{
		{err: domain.ErrInvalidInput, wantStatus: http.StatusUnprocessableEntity},
		{err: domain.ErrConflict, wantStatus: http.StatusConflict},
		{err: domain.ErrNotFound, wantStatus: http.StatusNotFound},
		{err: domain.ErrInvalidCredentials, wantStatus: http.StatusUnauthorized},
	} {
		response := httptest.NewRecorder()
		writeError(response, errors.Join(errors.New("context"), test.err))
		if response.Code != test.wantStatus {
			t.Errorf("status = %d, want %d", response.Code, test.wantStatus)
		}
		if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", contentType)
		}
	}
}
