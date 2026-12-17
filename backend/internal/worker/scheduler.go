package worker

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

const (
	userPageSize    = 100
	monitorPageSize = 100
)

type userIDPager interface {
	ListIDsAfter(context.Context, int64, int) ([]int64, error)
}

type dueMonitorPager interface {
	ListDueActive(context.Context, int64, int64, int) ([]domain.Monitor, error)
}

type backgroundSubmitter interface {
	SubmitBackground(domain.Monitor) error
}

type Scheduler struct {
	users    userIDPager
	monitors dueMonitorPager
	pool     backgroundSubmitter
	interval time.Duration

	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

func NewScheduler(users userIDPager, monitors dueMonitorPager, pool backgroundSubmitter, interval time.Duration) *Scheduler {
	if interval <= 0 {
		interval = 10 * time.Second
	}
	return &Scheduler{
		users:    users,
		monitors: monitors,
		pool:     pool,
		interval: interval,
		done:     make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	if s.cancel != nil {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.mu.Unlock()

	go func() {
		defer close(s.done)
		s.run(ctx)
	}()
}

func (s *Scheduler) Stop(ctx context.Context) error {
	s.mu.Lock()
	cancel := s.cancel
	s.mu.Unlock()
	if cancel == nil {
		return nil
	}
	cancel()
	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		select {
		case <-s.done:
			return nil
		default:
		}
		<-s.done
		return ctx.Err()
	}
}

func (s *Scheduler) run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	s.scanDue(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.scanDue(ctx)
		}
	}
}

func (s *Scheduler) scanDue(ctx context.Context) {
	var userCursor int64
	for ctx.Err() == nil {
		userIDs, err := s.users.ListIDsAfter(ctx, userCursor, userPageSize)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				slog.Error("list scheduler user IDs", "error", err)
			}
			return
		}
		if len(userIDs) == 0 {
			return
		}
		for _, userID := range userIDs {
			if ctx.Err() != nil {
				return
			}
			s.scanUserDue(ctx, userID)
			userCursor = userID
		}
		if len(userIDs) < userPageSize {
			return
		}
	}
}

func (s *Scheduler) scanUserDue(ctx context.Context, userID int64) {
	var monitorCursor int64
	for ctx.Err() == nil {
		monitors, err := s.monitors.ListDueActive(ctx, userID, monitorCursor, monitorPageSize)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				slog.Error("list due monitors", "user_id", userID, "error", err)
			}
			return
		}
		if len(monitors) == 0 {
			return
		}
		for _, monitor := range monitors {
			if err := s.pool.SubmitBackground(monitor); err != nil && !errors.Is(err, domain.ErrScanInProgress) {
				slog.Warn("skip due monitor dispatch", "monitor_id", monitor.ID, "error", err)
			}
			monitorCursor = monitor.ID
		}
		if len(monitors) < monitorPageSize {
			return
		}
	}
}
