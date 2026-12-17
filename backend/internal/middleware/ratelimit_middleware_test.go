package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestRateLimiterUsesRemoteAddrAndEnforcesLimit(t *testing.T) {
	limiter := NewRateLimiter(10, time.Minute)
	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for requestNumber := 1; requestNumber <= 11; requestNumber++ {
		request := httptest.NewRequest(http.MethodPost, "/login", nil)
		request.RemoteAddr = "203.0.113.8:4000"
		request.Header.Set("X-Forwarded-For", "192.0.2."+strconv.Itoa(requestNumber))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		expected := http.StatusNoContent
		if requestNumber == 11 {
			expected = http.StatusTooManyRequests
		}
		if response.Code != expected {
			t.Fatalf("request %d status = %d, want %d", requestNumber, response.Code, expected)
		}
	}
}

func TestRateLimiterRemovesExpiredEntriesWithoutBackgroundWorker(t *testing.T) {
	limiter := NewRateLimiter(100, time.Minute)
	now := time.Now()
	limiter.entries["expired"] = rateLimitEntry{windowStart: now.Add(-2 * time.Minute), requests: 1}
	if allowed, _ := limiter.allow("active", now); !allowed {
		t.Fatal("request was unexpectedly rejected")
	}
	if _, exists := limiter.entries["expired"]; exists {
		t.Fatal("expired IP entry was not cleaned up")
	}
}
