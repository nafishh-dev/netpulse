package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

type MonitorRepo struct {
	db *sql.DB
}

func NewMonitorRepo(db *sql.DB) *MonitorRepo {
	return &MonitorRepo{db: db}
}

func (r *MonitorRepo) Create(ctx context.Context, monitor *domain.Monitor) error {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO monitors (user_id, name, url, interval_seconds, is_active)
		 VALUES (?, ?, ?, ?, ?)`,
		monitor.UserID, monitor.Name, monitor.URL, monitor.IntervalSeconds, monitor.IsActive,
	)
	if err != nil {
		return fmt.Errorf("insert monitor: %w", err)
	}
	monitor.ID, err = result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get inserted monitor ID: %w", err)
	}
	return nil
}

func (r *MonitorRepo) ListByUser(ctx context.Context, userID int64) ([]domain.Monitor, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, name, url, interval_seconds, is_active, last_status,
		        last_status_code, last_latency_ms, last_security_score, last_checked_at,
		        created_at, updated_at
		 FROM monitors WHERE user_id = ? ORDER BY created_at DESC, id DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list monitors: %w", err)
	}
	defer rows.Close()

	monitors := make([]domain.Monitor, 0)
	for rows.Next() {
		monitor, err := scanMonitor(rows)
		if err != nil {
			return nil, fmt.Errorf("scan monitor: %w", err)
		}
		monitors = append(monitors, monitor)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate monitors: %w", err)
	}
	return monitors, nil
}

func (r *MonitorRepo) ListDueActive(ctx context.Context, userID, afterID int64, limit int) ([]domain.Monitor, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, name, url, interval_seconds, is_active, last_status,
		        last_status_code, last_latency_ms, last_security_score, last_checked_at,
		        created_at, updated_at
		 FROM monitors
		 WHERE user_id = ? AND is_active = TRUE AND id > ?
		   AND (last_checked_at IS NULL OR
		        last_checked_at <= DATE_SUB(UTC_TIMESTAMP(), INTERVAL interval_seconds SECOND))
		 ORDER BY id ASC LIMIT ?`,
		userID, afterID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list due monitors: %w", err)
	}
	defer rows.Close()

	monitors := make([]domain.Monitor, 0)
	for rows.Next() {
		monitor, err := scanMonitor(rows)
		if err != nil {
			return nil, fmt.Errorf("scan due monitor: %w", err)
		}
		monitors = append(monitors, monitor)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due monitors: %w", err)
	}
	return monitors, nil
}

func (r *MonitorRepo) GetByID(ctx context.Context, id, userID int64) (domain.Monitor, error) {
	monitor, err := scanMonitor(r.db.QueryRowContext(ctx,
		`SELECT id, user_id, name, url, interval_seconds, is_active, last_status,
		        last_status_code, last_latency_ms, last_security_score, last_checked_at,
		        created_at, updated_at
		 FROM monitors WHERE id = ? AND user_id = ?`,
		id, userID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Monitor{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Monitor{}, fmt.Errorf("get monitor: %w", err)
	}
	return monitor, nil
}

func (r *MonitorRepo) Update(ctx context.Context, monitor *domain.Monitor) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE monitors
		 SET name = ?, url = ?, interval_seconds = ?, is_active = ?
		 WHERE id = ? AND user_id = ?`,
		monitor.Name, monitor.URL, monitor.IntervalSeconds, monitor.IsActive,
		monitor.ID, monitor.UserID,
	)
	if err != nil {
		return fmt.Errorf("update monitor: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read updated monitor row count: %w", err)
	}
	if affected > 0 {
		return nil
	}

	var found int
	err = r.db.QueryRowContext(ctx,
		`SELECT 1 FROM monitors WHERE id = ? AND user_id = ?`,
		monitor.ID, monitor.UserID,
	).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check monitor ownership after update: %w", err)
	}
	return nil
}

func (r *MonitorRepo) UpdateLastScan(ctx context.Context, id, userID int64, result domain.ScanResult, checkedAt time.Time) (bool, error) {
	var statusCode any
	if result.StatusCode > 0 {
		statusCode = result.StatusCode
	}
	update, err := r.db.ExecContext(ctx,
		`UPDATE monitors
		 SET last_status = ?, last_status_code = ?, last_latency_ms = ?,
		     last_security_score = ?, last_checked_at = ?
		 WHERE id = ? AND user_id = ?`,
		result.Status, statusCode, result.LatencyMS, result.SecurityScore, checkedAt, id, userID,
	)
	if err != nil {
		return false, fmt.Errorf("update last monitor scan: %w", err)
	}
	affected, err := update.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("read updated monitor scan row count: %w", err)
	}
	return affected > 0, nil
}

func (r *MonitorRepo) Delete(ctx context.Context, id, userID int64) error {
	result, err := r.db.ExecContext(ctx,
		`DELETE FROM monitors WHERE id = ? AND user_id = ?`,
		id, userID,
	)
	if err != nil {
		return fmt.Errorf("delete monitor: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deleted monitor row count: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMonitor(row rowScanner) (domain.Monitor, error) {
	var monitor domain.Monitor
	var statusCode, latency, score sql.NullInt64
	var checkedAt sql.NullTime
	err := row.Scan(
		&monitor.ID, &monitor.UserID, &monitor.Name, &monitor.URL,
		&monitor.IntervalSeconds, &monitor.IsActive, &monitor.LastStatus,
		&statusCode, &latency, &score, &checkedAt, &monitor.CreatedAt, &monitor.UpdatedAt,
	)
	if err != nil {
		return domain.Monitor{}, err
	}
	monitor.LastStatusCode = nullableInt(statusCode)
	monitor.LastLatencyMS = nullableInt(latency)
	monitor.LastSecurityScore = nullableInt(score)
	if checkedAt.Valid {
		monitor.LastCheckedAt = &checkedAt.Time
	}
	return monitor, nil
}

func nullableInt(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	result := int(value.Int64)
	return &result
}
