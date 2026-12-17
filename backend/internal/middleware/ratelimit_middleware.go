package middleware

import (
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type rateLimitEntry struct {
	windowStart time.Time
	requests    int
}

type RateLimiter struct {
	mu          sync.Mutex
	entries     map[string]rateLimitEntry
	limit       int
	window      time.Duration
	lastCleanup time.Time
	maxIPs      int
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		entries: make(map[string]rateLimitEntry),
		limit:   limit,
		window:  window,
		maxIPs:  10000,
	}
}

func (l *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		ip := clientIP(r.RemoteAddr)
		allowed, retryAfter := l.allow(ip, now)
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())+1))
			writeJSONError(w, http.StatusTooManyRequests, "rate_limited", "Terlalu banyak permintaan. Coba lagi nanti.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (l *RateLimiter) allow(ip string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastCleanup) >= l.window {
		l.removeExpired(now)
		l.lastCleanup = now
	}
	entry, exists := l.entries[ip]
	if !exists && len(l.entries) >= l.maxIPs {
		l.removeExpired(now)
		if len(l.entries) >= l.maxIPs {
			return false, l.window
		}
	}
	if !exists || now.Sub(entry.windowStart) >= l.window {
		l.entries[ip] = rateLimitEntry{windowStart: now, requests: 1}
	} else if entry.requests < l.limit {
		entry.requests++
		l.entries[ip] = entry
	} else {
		return false, l.window - now.Sub(entry.windowStart)
	}

	return true, 0
}

func (l *RateLimiter) removeExpired(now time.Time) {
	for ip, entry := range l.entries {
		if now.Sub(entry.windowStart) >= l.window {
			delete(l.entries, ip)
		}
	}
}

func clientIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil {
		return host
	}
	return strings.Trim(remoteAddr, "[]")
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]any{
		"data":   nil,
		"meta":   nil,
		"errors": []map[string]string{{"code": code, "message": message}},
	}); err != nil {
		slog.Error("write middleware JSON error", "error", err)
	}
}
