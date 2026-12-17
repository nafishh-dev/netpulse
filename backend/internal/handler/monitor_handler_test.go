package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/nafishh-dev/netpulse/backend/internal/domain"
	"github.com/nafishh-dev/netpulse/backend/internal/middleware"
	"github.com/nafishh-dev/netpulse/backend/internal/service"
)

const testJWTSecret = "01234567890123456789012345678901"

type testMonitorService struct {
	detail   service.MonitorDetail
	getErr   error
	getCalls int
	lastID   int64
	lastUser int64
}

func (s *testMonitorService) Create(context.Context, int64, service.MonitorInput) (domain.Monitor, error) {
	return domain.Monitor{}, nil
}

func (s *testMonitorService) List(context.Context, int64) (service.MonitorList, error) {
	return service.MonitorList{}, nil
}

func (s *testMonitorService) Get(_ context.Context, id, userID int64) (service.MonitorDetail, error) {
	s.getCalls++
	s.lastID = id
	s.lastUser = userID
	return s.detail, s.getErr
}

func (s *testMonitorService) Update(context.Context, int64, int64, service.MonitorInput) (domain.Monitor, error) {
	return domain.Monitor{}, nil
}

func (s *testMonitorService) Delete(context.Context, int64, int64) error {
	return nil
}

type testManualScanDispatcher struct {
	outcome domain.ScanOutcome
	err     error
	calls   int
}

func (d *testManualScanDispatcher) SubmitManual(domain.Monitor) (<-chan domain.ScanOutcome, error) {
	d.calls++
	if d.err != nil {
		return nil, d.err
	}
	result := make(chan domain.ScanOutcome, 1)
	result <- d.outcome
	return result, nil
}

func TestManualScanReturnsNotFoundForAnotherUsersMonitor(t *testing.T) {
	serviceFake := &testMonitorService{getErr: domain.ErrNotFound}
	dispatcher := &testManualScanDispatcher{}
	response := serveManualScan(serviceFake, dispatcher, 10, time.Minute, "203.0.113.8:4000")

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", response.Code)
	}
	if dispatcher.calls != 0 {
		t.Fatalf("dispatcher calls = %d, want 0 for an unowned monitor", dispatcher.calls)
	}
	if serviceFake.lastID != 8 || serviceFake.lastUser != 7 {
		t.Fatalf("ownership lookup used monitor/user IDs %d/%d, want 8/7", serviceFake.lastID, serviceFake.lastUser)
	}
}

func TestManualScanWaitsForPoolResultAndRateLimitsAt429(t *testing.T) {
	now := time.Now()
	serviceFake := &testMonitorService{
		detail: service.MonitorDetail{
			Monitor: domain.Monitor{ID: 8, UserID: 7},
		},
	}
	dispatcher := &testManualScanDispatcher{
		outcome: domain.ScanOutcome{
			Result: domain.ScanResult{Status: domain.ScanStatusUp, StatusCode: http.StatusOK},
			CheckLog: domain.CheckLog{
				ID: 19, MonitorID: 8, Status: domain.ScanStatusUp, CheckedAt: now,
			},
		},
	}

	router := newManualScanRouter(serviceFake, dispatcher, middleware.NewRateLimiter(1, time.Minute))
	first := requestManualScan(router, "203.0.113.8:4000")
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d, want 200: %s", first.Code, first.Body.String())
	}
	if !strings.Contains(first.Body.String(), `"scan_result"`) || !strings.Contains(first.Body.String(), `"check_log"`) {
		t.Fatalf("200 response does not include scan result and log: %s", first.Body.String())
	}
	second := requestManualScan(router, "203.0.113.8:4000")
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want 429: %s", second.Code, second.Body.String())
	}
	if dispatcher.calls != 1 {
		t.Fatalf("dispatcher calls = %d, want one accepted scan", dispatcher.calls)
	}
}

func TestManualScanMapsInFlightAndQueueFullErrors(t *testing.T) {
	for _, test := range []struct {
		err        error
		statusCode int
	}{
		{err: domain.ErrScanInProgress, statusCode: http.StatusConflict},
		{err: domain.ErrUnavailable, statusCode: http.StatusServiceUnavailable},
	} {
		serviceFake := &testMonitorService{detail: service.MonitorDetail{Monitor: domain.Monitor{ID: 8, UserID: 7}}}
		dispatcher := &testManualScanDispatcher{err: test.err}
		response := serveManualScan(serviceFake, dispatcher, 10, time.Minute, "203.0.113.8:4000")
		if response.Code != test.statusCode {
			t.Errorf("error %v status = %d, want %d", test.err, response.Code, test.statusCode)
		}
	}
}

func serveManualScan(
	monitorService *testMonitorService,
	dispatcher *testManualScanDispatcher,
	limit int,
	window time.Duration,
	remoteAddr string,
) *httptest.ResponseRecorder {
	router := newManualScanRouter(monitorService, dispatcher, middleware.NewRateLimiter(limit, window))
	return requestManualScan(router, remoteAddr)
}

func newManualScanRouter(
	monitorService *testMonitorService,
	dispatcher *testManualScanDispatcher,
	limiter *middleware.RateLimiter,
) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.Auth([]byte(testJWTSecret)))
	router.With(limiter.Middleware).Post("/api/v1/monitors/{id}/scan", NewMonitorHandler(monitorService, dispatcher).Scan)
	return router
}

func requestManualScan(router http.Handler, remoteAddr string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/monitors/8/scan", nil)
	request.RemoteAddr = remoteAddr
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &jwt.RegisteredClaims{Subject: strconv.FormatInt(7, 10)})
	tokenString, err := token.SignedString([]byte(testJWTSecret))
	if err != nil {
		panic(err)
	}
	request.Header.Set("Authorization", "Bearer "+tokenString)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}
