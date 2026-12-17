package domain

import (
	"context"
	"time"
)

type HeaderSnapshot struct {
	Name    string `json:"name"`
	Present bool   `json:"present"`
	Value   string `json:"value"`
}

type CheckLog struct {
	ID              int64            `json:"id"`
	MonitorID       int64            `json:"monitor_id"`
	Status          ScanStatus       `json:"status"`
	StatusCode      *int             `json:"status_code"`
	LatencyMS       int              `json:"latency_ms"`
	SecurityScore   int              `json:"security_score"`
	HeadersSnapshot []HeaderSnapshot `json:"headers_snapshot"`
	ErrorMessage    *string          `json:"error_message"`
	CheckedAt       time.Time        `json:"checked_at"`
}

type CheckLogRepository interface {
	Create(ctx context.Context, userID int64, checkLog *CheckLog) error
	ListByMonitor(ctx context.Context, monitorID, userID int64, limit int) ([]CheckLog, error)
}

type ScanOutcome struct {
	Result   ScanResult `json:"scan_result"`
	CheckLog CheckLog   `json:"check_log"`
	Err      error      `json:"-"`
}
