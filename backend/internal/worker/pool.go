package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
	"github.com/nafishh-dev/netpulse/backend/internal/scanner"
)

const (
	WorkerCount   = 10
	QueueCapacity = 10
)

type monitorScanUpdater interface {
	UpdateLastScan(context.Context, int64, int64, domain.ScanResult, time.Time) (bool, error)
}

type checkLogWriter interface {
	Create(context.Context, int64, *domain.CheckLog) error
}

type safeHTTPClientFactory interface {
	SafeHTTPClient() *http.Client
}

type scanJob struct {
	monitor domain.Monitor
	result  chan domain.ScanOutcome
}

type Pool struct {
	monitors monitorScanUpdater
	checkLog checkLogWriter
	client   *http.Client
	jobs     chan scanJob
	done     chan struct{}

	mu        sync.Mutex
	inFlight  map[int64]struct{}
	accepting bool
	started   bool
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	stopOnce  sync.Once
}

func NewPool(monitors monitorScanUpdater, checkLog checkLogWriter, clientFactory safeHTTPClientFactory) *Pool {
	return &Pool{
		monitors: monitors,
		checkLog: checkLog,
		client:   clientFactory.SafeHTTPClient(),
		jobs:     make(chan scanJob, QueueCapacity),
		done:     make(chan struct{}),
		inFlight: make(map[int64]struct{}),
	}
}

func (p *Pool) Start() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.started {
		return errors.New("worker pool already started")
	}
	p.started = true
	p.accepting = true
	p.ctx, p.cancel = context.WithCancel(context.Background())
	p.wg.Add(WorkerCount)
	for range WorkerCount {
		go p.run()
	}
	go func() {
		p.wg.Wait()
		close(p.done)
	}()
	return nil
}

func (p *Pool) SubmitManual(monitor domain.Monitor) (<-chan domain.ScanOutcome, error) {
	result := make(chan domain.ScanOutcome, 1)
	if err := p.enqueue(scanJob{monitor: monitor, result: result}); err != nil {
		return nil, err
	}
	return result, nil
}

func (p *Pool) SubmitBackground(monitor domain.Monitor) error {
	return p.enqueue(scanJob{monitor: monitor})
}

func (p *Pool) enqueue(job scanJob) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.started || !p.accepting {
		return domain.ErrUnavailable
	}
	if _, exists := p.inFlight[job.monitor.ID]; exists {
		return domain.ErrScanInProgress
	}
	p.inFlight[job.monitor.ID] = struct{}{}
	select {
	case p.jobs <- job:
		return nil
	default:
		delete(p.inFlight, job.monitor.ID)
		return domain.ErrUnavailable
	}
}

func (p *Pool) Stop(ctx context.Context) error {
	p.mu.Lock()
	if !p.started {
		p.mu.Unlock()
		return nil
	}
	p.stopOnce.Do(func() {
		p.accepting = false
		close(p.jobs)
	})
	p.mu.Unlock()

	select {
	case <-p.done:
		p.cancel()
		p.client.CloseIdleConnections()
		return nil
	case <-ctx.Done():
		select {
		case <-p.done:
			p.cancel()
			p.client.CloseIdleConnections()
			return nil
		default:
		}
		p.cancel()
		<-p.done
		p.client.CloseIdleConnections()
		return ctx.Err()
	}
}

func (p *Pool) run() {
	defer p.wg.Done()
	for {
		select {
		case <-p.ctx.Done():
			return
		case job, ok := <-p.jobs:
			if !ok {
				return
			}
			outcome := p.process(job)
			p.mu.Lock()
			delete(p.inFlight, job.monitor.ID)
			p.mu.Unlock()
			if job.result != nil {
				job.result <- outcome
			}
		}
	}
}

func (p *Pool) process(job scanJob) domain.ScanOutcome {
	result, probeErr := scanner.Probe(p.ctx, job.monitor.URL, p.client)
	checkedAt := time.Now().UTC()
	checkLog := domain.CheckLog{
		MonitorID:       job.monitor.ID,
		Status:          result.Status,
		StatusCode:      statusCodePointer(result.StatusCode),
		LatencyMS:       result.LatencyMS,
		SecurityScore:   result.SecurityScore,
		HeadersSnapshot: makeHeaderSnapshot(result.Headers),
		CheckedAt:       checkedAt,
	}
	if probeErr != nil {
		message := scanner.SanitizeHeaderValue(safeProbeError(probeErr))
		checkLog.ErrorMessage = &message
	}

	outcome := domain.ScanOutcome{Result: result, CheckLog: checkLog}
	updated, err := p.monitors.UpdateLastScan(p.ctx, job.monitor.ID, job.monitor.UserID, result, checkedAt)
	switch {
	case err != nil:
		outcome.Err = fmt.Errorf("update monitor scan: %w", err)
	case !updated:
		outcome.Err = domain.ErrNotFound
	default:
		if err := p.checkLog.Create(p.ctx, job.monitor.UserID, &checkLog); err != nil {
			outcome.Err = fmt.Errorf("store monitor check log: %w", err)
		} else {
			outcome.CheckLog = checkLog
			logIncidentTransition(job.monitor, result)
		}
	}
	if outcome.Err != nil && !errors.Is(outcome.Err, domain.ErrNotFound) {
		slog.Error("persist monitor scan", "monitor_id", job.monitor.ID, "error", outcome.Err)
	}
	return outcome
}

func statusCodePointer(statusCode int) *int {
	if statusCode <= 0 {
		return nil
	}
	return &statusCode
}

func makeHeaderSnapshot(headers []domain.HeaderAssessment) []domain.HeaderSnapshot {
	snapshot := make([]domain.HeaderSnapshot, 0, len(headers))
	for _, header := range headers {
		snapshot = append(snapshot, domain.HeaderSnapshot{
			Name:    header.Name,
			Present: header.Present,
			Value:   scanner.SanitizeHeaderValue(header.Value),
		})
	}
	return snapshot
}

func safeProbeError(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "HTTP probe timed out"
	case errors.Is(err, context.Canceled):
		return "HTTP probe canceled"
	default:
		return "HTTP probe failed"
	}
}

func logIncidentTransition(monitor domain.Monitor, result domain.ScanResult) {
	previous := domain.ScanStatus(monitor.LastStatus)
	if (previous == domain.ScanStatusUp || previous == domain.ScanStatusDown) && previous != result.Status {
		slog.Info("monitor status changed",
			"monitor_id", monitor.ID,
			"from_status", previous,
			"to_status", result.Status,
		)
	}
}
