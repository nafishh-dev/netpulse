package worker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

type testHTTPClientFactory struct {
	client *http.Client
}

func (f testHTTPClientFactory) SafeHTTPClient() *http.Client {
	return f.client
}

type testScanRepository struct {
	updates atomic.Int64
}

func (r *testScanRepository) UpdateLastScan(_ context.Context, _, _ int64, _ domain.ScanResult, _ time.Time) (bool, error) {
	r.updates.Add(1)
	return true, nil
}

type testCheckLogWriter struct {
	created atomic.Int64
}

func (w *testCheckLogWriter) Create(_ context.Context, _ int64, checkLog *domain.CheckLog) error {
	checkLog.ID = w.created.Add(1)
	return nil
}

func TestPoolLimitsConcurrentProbesToTen(t *testing.T) {
	var active, maxActive, started atomic.Int64
	release := make(chan struct{})
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		current := active.Add(1)
		for max := maxActive.Load(); current > max; max = maxActive.Load() {
			if maxActive.CompareAndSwap(max, current) {
				break
			}
		}
		started.Add(1)
		select {
		case <-release:
		case <-request.Context().Done():
			active.Add(-1)
			return nil, request.Context().Err()
		}
		active.Add(-1)
		return testResponse(request), nil
	})}
	repo := &testScanRepository{}
	logs := &testCheckLogWriter{}
	pool := NewPool(repo, logs, testHTTPClientFactory{client: client})
	if err := pool.Start(); err != nil {
		t.Fatal(err)
	}

	for id := int64(1); id <= WorkerCount; id++ {
		if err := pool.SubmitBackground(testMonitor(id, "PENDING")); err != nil {
			t.Fatalf("SubmitBackground(%d): %v", id, err)
		}
	}
	waitFor(t, func() bool { return started.Load() == WorkerCount })
	for id := int64(WorkerCount + 1); id <= 20; id++ {
		if err := pool.SubmitBackground(testMonitor(id, "PENDING")); err != nil {
			t.Fatalf("SubmitBackground(%d): %v", id, err)
		}
	}
	if got := maxActive.Load(); got != WorkerCount {
		t.Fatalf("maximum active probes = %d, want %d", got, WorkerCount)
	}
	close(release)
	waitFor(t, func() bool { return logs.created.Load() == 20 })
	stopPool(t, pool)
}

func TestPoolDeduplicatesMonitorWhileInFlight(t *testing.T) {
	release := make(chan struct{})
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		select {
		case <-release:
			return testResponse(request), nil
		case <-request.Context().Done():
			return nil, request.Context().Err()
		}
	})}
	pool := NewPool(&testScanRepository{}, &testCheckLogWriter{}, testHTTPClientFactory{client: client})
	if err := pool.Start(); err != nil {
		t.Fatal(err)
	}
	monitor := testMonitor(23, "UP")
	result, err := pool.SubmitManual(monitor)
	if err != nil {
		t.Fatal(err)
	}
	second, err := pool.SubmitManual(monitor)
	if !errors.Is(err, domain.ErrScanInProgress) || second != nil {
		t.Fatalf("second SubmitManual() = (%v, %v), want ErrScanInProgress and no channel", second, err)
	}
	close(release)
	select {
	case outcome := <-result:
		if outcome.Err != nil {
			t.Fatalf("scan outcome error = %v", outcome.Err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("manual scan did not finish")
	}
	stopPool(t, pool)
}

func TestLogIncidentTransitionOnlyForActualStatusChanges(t *testing.T) {
	var output strings.Builder
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	logIncidentTransition(testMonitor(1, "PENDING"), domain.ScanResult{Status: domain.ScanStatusUp})
	if output.Len() != 0 {
		t.Fatalf("initial scan logged incident: %q", output.String())
	}
	logIncidentTransition(testMonitor(1, "UP"), domain.ScanResult{Status: domain.ScanStatusDown})
	logIncidentTransition(testMonitor(1, "DOWN"), domain.ScanResult{Status: domain.ScanStatusUp})
	got := output.String()
	if strings.Count(got, "monitor status changed") != 2 {
		t.Fatalf("incident count = %d, want 2: %q", strings.Count(got, "monitor status changed"), got)
	}
	if !strings.Contains(got, "from_status=UP") || !strings.Contains(got, "to_status=DOWN") ||
		!strings.Contains(got, "from_status=DOWN") || !strings.Contains(got, "to_status=UP") {
		t.Fatalf("incident transitions missing from log: %q", got)
	}
	if strings.Contains(got, "https://") || strings.Contains(got, "secret") {
		t.Fatalf("incident log contains target or secret: %q", got)
	}
}

func TestPoolCancelsProbeAndWaitsForWorkersOnShutdownTimeout(t *testing.T) {
	started := make(chan struct{})
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		close(started)
		<-request.Context().Done()
		return nil, request.Context().Err()
	})}
	pool := NewPool(&testScanRepository{}, &testCheckLogWriter{}, testHTTPClientFactory{client: client})
	if err := pool.Start(); err != nil {
		t.Fatal(err)
	}
	if err := pool.SubmitBackground(testMonitor(31, "PENDING")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("probe did not start")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err := pool.Stop(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Stop() error = %v, want deadline exceeded after forced cancellation", err)
	}
	select {
	case <-pool.done:
	default:
		t.Fatal("worker pool returned before all workers stopped")
	}
}

func testMonitor(id int64, status string) domain.Monitor {
	return domain.Monitor{ID: id, UserID: 7, URL: "https://public.example", LastStatus: status}
}

func testResponse(request *http.Request) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("")),
		Request:    request,
	}
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("condition was not met before timeout")
}

func stopPool(t *testing.T, pool *Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := pool.Stop(ctx); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}
}
