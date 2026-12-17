package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

var monitorTestDriverID atomic.Uint64

type monitorTestDriver struct {
	owned bool
}

func (d monitorTestDriver) Open(string) (driver.Conn, error) {
	return monitorTestConn{owned: d.owned}, nil
}

type monitorTestConn struct {
	owned bool
}

func (monitorTestConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("Prepare is not supported")
}

func (monitorTestConn) Close() error {
	return nil
}

func (monitorTestConn) Begin() (driver.Tx, error) {
	return nil, errors.New("transactions are not supported")
}

func (c monitorTestConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if !strings.Contains(query, "WHERE id = ? AND user_id = ?") {
		return nil, fmt.Errorf("UPDATE query is missing ownership predicates: %s", query)
	}
	if len(args) != 6 || args[4].Value != int64(7) || args[5].Value != int64(42) {
		return nil, fmt.Errorf("UPDATE arguments do not include expected monitor/user IDs: %#v", args)
	}
	return driver.RowsAffected(0), nil
}

func (c monitorTestConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if !strings.Contains(query, "SELECT 1 FROM monitors WHERE id = ? AND user_id = ?") {
		return nil, fmt.Errorf("ownership check query is invalid: %s", query)
	}
	if len(args) != 2 || args[0].Value != int64(7) || args[1].Value != int64(42) {
		return nil, fmt.Errorf("ownership check arguments are invalid: %#v", args)
	}
	if !c.owned {
		return &monitorTestRows{hasRow: false}, nil
	}
	return &monitorTestRows{hasRow: true}, nil
}

type monitorTestRows struct {
	hasRow bool
	read   bool
}

func (r *monitorTestRows) Columns() []string {
	return []string{"1"}
}

func (r *monitorTestRows) Close() error {
	return nil
}

func (r *monitorTestRows) Next(destination []driver.Value) error {
	if r.read || !r.hasRow {
		return io.EOF
	}
	r.read = true
	destination[0] = int64(1)
	return nil
}

func openMonitorTestDB(t *testing.T, owned bool) *sql.DB {
	t.Helper()
	name := fmt.Sprintf("monitor-test-%d", monitorTestDriverID.Add(1))
	sql.Register(name, monitorTestDriver{owned: owned})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	return db
}

func TestMonitorRepoUpdateTreatsUnchangedOwnedRowAsSuccess(t *testing.T) {
	repo := NewMonitorRepo(openMonitorTestDB(t, true))
	err := repo.Update(context.Background(), &domain.Monitor{
		ID: 7, UserID: 42, Name: "unchanged", URL: "https://public.example", IntervalSeconds: 60,
	})
	if err != nil {
		t.Fatalf("Update() returned %v for an existing unchanged row", err)
	}
}

func TestMonitorRepoUpdateReturnsNotFoundWhenOwnershipCheckMisses(t *testing.T) {
	repo := NewMonitorRepo(openMonitorTestDB(t, false))
	err := repo.Update(context.Background(), &domain.Monitor{
		ID: 7, UserID: 42, Name: "changed", URL: "https://public.example", IntervalSeconds: 60,
	})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update() error = %v, want ErrNotFound", err)
	}
}
