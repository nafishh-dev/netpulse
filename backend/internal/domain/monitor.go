package domain

import (
	"context"
	"time"
)

type Monitor struct {
	ID                int64      `json:"id"`
	UserID            int64      `json:"user_id"`
	Name              string     `json:"name"`
	URL               string     `json:"url"`
	IntervalSeconds   int        `json:"interval_seconds"`
	IsActive          bool       `json:"is_active"`
	LastStatus        string     `json:"last_status"`
	LastStatusCode    *int       `json:"last_status_code"`
	LastLatencyMS     *int       `json:"last_latency_ms"`
	LastSecurityScore *int       `json:"last_security_score"`
	LastCheckedAt     *time.Time `json:"last_checked_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type MonitorRepository interface {
	Create(ctx context.Context, monitor *Monitor) error
	ListByUser(ctx context.Context, userID int64) ([]Monitor, error)
	ListDueActive(ctx context.Context, userID, afterID int64, limit int) ([]Monitor, error)
	GetByID(ctx context.Context, id, userID int64) (Monitor, error)
	Update(ctx context.Context, monitor *Monitor) error
	UpdateLastScan(ctx context.Context, id, userID int64, result ScanResult, checkedAt time.Time) (bool, error)
	Delete(ctx context.Context, id, userID int64) error
}
