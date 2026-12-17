package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/nafishh-dev/netpulse/backend/internal/config"
)

func Open(ctx context.Context, cfg config.Config) (*sql.DB, error) {
	db, err := sql.Open("mysql", applicationDSN(cfg))
	if err != nil {
		return nil, fmt.Errorf("open MySQL connection: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		if closeErr := db.Close(); closeErr != nil {
			return nil, fmt.Errorf("ping MySQL: %w (close connection: %v)", err, closeErr)
		}
		return nil, fmt.Errorf("ping MySQL: %w", err)
	}
	return db, nil
}

func applicationDSN(cfg config.Config) string {
	driverCfg := mysql.NewConfig()
	driverCfg.User = cfg.DBUser
	driverCfg.Passwd = cfg.DBPassword
	driverCfg.Net = "tcp"
	driverCfg.Addr = net.JoinHostPort(cfg.DBHost, cfg.DBPort)
	driverCfg.DBName = cfg.DBName
	driverCfg.ParseTime = true
	return driverCfg.FormatDSN()
}
