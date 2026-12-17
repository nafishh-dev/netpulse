package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

type CheckLogRepo struct {
	db *sql.DB
}

func NewCheckLogRepo(db *sql.DB) *CheckLogRepo {
	return &CheckLogRepo{db: db}
}

func (r *CheckLogRepo) Create(ctx context.Context, userID int64, checkLog *domain.CheckLog) error {
	headers, err := json.Marshal(checkLog.HeadersSnapshot)
	if err != nil {
		return fmt.Errorf("encode check log headers: %w", err)
	}

	var statusCode, errorMessage any
	if checkLog.StatusCode != nil {
		statusCode = *checkLog.StatusCode
	}
	if checkLog.ErrorMessage != nil {
		errorMessage = *checkLog.ErrorMessage
	}
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO check_logs
			(monitor_id, status, status_code, latency_ms, security_score,
			 headers_snapshot, error_message, checked_at)
		 SELECT ?, ?, ?, ?, ?, ?, ?, ?
		 FROM monitors WHERE id = ? AND user_id = ?`,
		checkLog.MonitorID, checkLog.Status, statusCode, checkLog.LatencyMS,
		checkLog.SecurityScore, headers, errorMessage, checkLog.CheckedAt,
		checkLog.MonitorID, userID,
	)
	if err != nil {
		var mysqlErr *mysqlDriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1452 {
			return domain.ErrNotFound
		}
		return fmt.Errorf("insert check log: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read inserted check log row count: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	checkLog.ID, err = result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get inserted check log ID: %w", err)
	}
	return nil
}

func (r *CheckLogRepo) ListByMonitor(ctx context.Context, monitorID, userID int64, limit int) ([]domain.CheckLog, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT check_logs.id, check_logs.monitor_id, check_logs.status,
		        check_logs.status_code, check_logs.latency_ms, check_logs.security_score,
		        check_logs.headers_snapshot, check_logs.error_message, check_logs.checked_at
		 FROM check_logs
		 INNER JOIN monitors ON monitors.id = check_logs.monitor_id
		 WHERE check_logs.monitor_id = ? AND monitors.user_id = ?
		 ORDER BY check_logs.checked_at DESC, check_logs.id DESC LIMIT ?`,
		monitorID, userID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list monitor check logs: %w", err)
	}
	defer rows.Close()

	checkLogs := make([]domain.CheckLog, 0)
	for rows.Next() {
		var checkLog domain.CheckLog
		var statusCode sql.NullInt64
		var message sql.NullString
		var headers []byte
		if err := rows.Scan(
			&checkLog.ID, &checkLog.MonitorID, &checkLog.Status,
			&statusCode, &checkLog.LatencyMS, &checkLog.SecurityScore,
			&headers, &message, &checkLog.CheckedAt,
		); err != nil {
			return nil, fmt.Errorf("scan monitor check log: %w", err)
		}
		checkLog.StatusCode = nullableInt(statusCode)
		if message.Valid {
			checkLog.ErrorMessage = &message.String
		}
		if err := json.Unmarshal(headers, &checkLog.HeadersSnapshot); err != nil {
			return nil, fmt.Errorf("decode check log headers: %w", err)
		}
		checkLogs = append(checkLogs, checkLog)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate monitor check logs: %w", err)
	}
	return checkLogs, nil
}
