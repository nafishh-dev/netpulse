package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

type MonitorService struct {
	monitors interface {
		Create(context.Context, *domain.Monitor) error
		ListByUser(context.Context, int64) ([]domain.Monitor, error)
		GetByID(context.Context, int64, int64) (domain.Monitor, error)
		Update(context.Context, *domain.Monitor) error
		Delete(context.Context, int64, int64) error
	}
	checkLogs interface {
		ListByMonitor(context.Context, int64, int64, int) ([]domain.CheckLog, error)
	}
	validator interface {
		Validate(context.Context, string) error
	}
}

type MonitorDetail struct {
	Monitor         domain.Monitor          `json:"monitor"`
	HeadersSnapshot []domain.HeaderSnapshot `json:"headers_snapshot"`
	CheckLogs       []domain.CheckLog       `json:"check_logs"`
}

type MonitorSummary struct {
	Total        int     `json:"total"`
	UP           int     `json:"up"`
	Down         int     `json:"down"`
	AvgLatencyMS float64 `json:"avg_latency_ms"`
}

type MonitorList struct {
	Monitors []domain.Monitor `json:"monitors"`
	Summary  MonitorSummary   `json:"summary"`
}

type MonitorInput struct {
	Name            string
	URL             string
	IntervalSeconds int
	IsActive        *bool
}

func NewMonitorService(monitors interface {
	Create(context.Context, *domain.Monitor) error
	ListByUser(context.Context, int64) ([]domain.Monitor, error)
	GetByID(context.Context, int64, int64) (domain.Monitor, error)
	Update(context.Context, *domain.Monitor) error
	Delete(context.Context, int64, int64) error
}, checkLogs interface {
	ListByMonitor(context.Context, int64, int64, int) ([]domain.CheckLog, error)
}, validator interface {
	Validate(context.Context, string) error
}) *MonitorService {
	return &MonitorService{monitors: monitors, checkLogs: checkLogs, validator: validator}
}

func (s *MonitorService) Create(ctx context.Context, userID int64, input MonitorInput) (domain.Monitor, error) {
	monitor, err := normalizeMonitorInput(input)
	if err != nil {
		return domain.Monitor{}, err
	}
	if err := s.validator.Validate(ctx, monitor.URL); err != nil {
		return domain.Monitor{}, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}
	monitor.UserID = userID
	monitor.IsActive = true
	if input.IsActive != nil {
		monitor.IsActive = *input.IsActive
	}
	monitor.LastStatus = "PENDING"
	if err := s.monitors.Create(ctx, &monitor); err != nil {
		return domain.Monitor{}, fmt.Errorf("create monitor: %w", err)
	}
	return monitor, nil
}

func (s *MonitorService) List(ctx context.Context, userID int64) (MonitorList, error) {
	monitors, err := s.monitors.ListByUser(ctx, userID)
	if err != nil {
		return MonitorList{}, fmt.Errorf("list monitors: %w", err)
	}
	result := MonitorList{Monitors: monitors}
	result.Summary.Total = len(monitors)
	latencyCount := 0
	latencyTotal := 0
	for _, monitor := range monitors {
		switch monitor.LastStatus {
		case "UP":
			result.Summary.UP++
		case "DOWN":
			result.Summary.Down++
		}
		if monitor.LastLatencyMS != nil {
			latencyCount++
			latencyTotal += *monitor.LastLatencyMS
		}
	}
	if latencyCount > 0 {
		result.Summary.AvgLatencyMS = math.Round(float64(latencyTotal)/float64(latencyCount)*100) / 100
	}
	return result, nil
}

func (s *MonitorService) Get(ctx context.Context, id, userID int64) (MonitorDetail, error) {
	monitor, err := s.monitors.GetByID(ctx, id, userID)
	if err != nil {
		return MonitorDetail{}, fmt.Errorf("get monitor: %w", err)
	}
	checkLogs, err := s.checkLogs.ListByMonitor(ctx, id, userID, 20)
	if err != nil {
		return MonitorDetail{}, fmt.Errorf("list monitor check logs: %w", err)
	}
	headersSnapshot := make([]domain.HeaderSnapshot, 0)
	if len(checkLogs) > 0 {
		headersSnapshot = checkLogs[0].HeadersSnapshot
	}
	return MonitorDetail{Monitor: monitor, HeadersSnapshot: headersSnapshot, CheckLogs: checkLogs}, nil
}

func (s *MonitorService) Update(ctx context.Context, id, userID int64, input MonitorInput) (domain.Monitor, error) {
	existing, err := s.monitors.GetByID(ctx, id, userID)
	if err != nil {
		return domain.Monitor{}, fmt.Errorf("find monitor to update: %w", err)
	}
	monitor, err := normalizeMonitorInput(input)
	if err != nil {
		return domain.Monitor{}, err
	}
	if err := s.validator.Validate(ctx, monitor.URL); err != nil {
		return domain.Monitor{}, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}
	existing.Name = monitor.Name
	existing.URL = monitor.URL
	existing.IntervalSeconds = monitor.IntervalSeconds
	if input.IsActive != nil {
		existing.IsActive = *input.IsActive
	}
	if err := s.monitors.Update(ctx, &existing); err != nil {
		return domain.Monitor{}, fmt.Errorf("update monitor: %w", err)
	}
	return existing, nil
}

func (s *MonitorService) Delete(ctx context.Context, id, userID int64) error {
	if err := s.monitors.Delete(ctx, id, userID); err != nil {
		return fmt.Errorf("delete monitor: %w", err)
	}
	return nil
}

func normalizeMonitorInput(input MonitorInput) (domain.Monitor, error) {
	name := strings.TrimSpace(input.Name)
	rawURL := strings.TrimSpace(input.URL)
	if name == "" || len(name) > 100 || rawURL == "" || len(rawURL) > 500 {
		return domain.Monitor{}, domain.ErrInvalidInput
	}
	interval := input.IntervalSeconds
	if interval == 0 {
		interval = 60
	}
	if interval < 1 {
		return domain.Monitor{}, errors.Join(domain.ErrInvalidInput, errors.New("interval_seconds must be positive"))
	}
	return domain.Monitor{Name: name, URL: rawURL, IntervalSeconds: interval}, nil
}
