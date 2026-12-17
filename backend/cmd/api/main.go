package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	mysqlMigrate "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/nafishh-dev/netpulse/backend/internal/config"
	"github.com/nafishh-dev/netpulse/backend/internal/database"
	"github.com/nafishh-dev/netpulse/backend/internal/handler"
	"github.com/nafishh-dev/netpulse/backend/internal/middleware"
	"github.com/nafishh-dev/netpulse/backend/internal/repository"
	"github.com/nafishh-dev/netpulse/backend/internal/service"
)

func main() {
	migrateOnly := flag.Bool("migrate", false, "apply pending database migrations and exit")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("load configuration", "error", err)
		os.Exit(1)
	}
	if *migrateOnly {
		if err := runMigrations(cfg); err != nil {
			slog.Error("run migrations", "error", err)
			os.Exit(1)
		}
		return
	}
	if err := serve(cfg); err != nil {
		slog.Error("serve API", "error", err)
		os.Exit(1)
	}
}

func serve(cfg config.Config) error {
	dbCtx, cancelDB := context.WithTimeout(context.Background(), 5*time.Second)
	db, err := database.Open(dbCtx, cfg)
	cancelDB()
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("close database", "error", err)
		}
	}()

	users := repository.NewUserRepo(db)
	monitors := repository.NewMonitorRepo(db)
	authService := service.NewAuthService(users, cfg.JWTSecret, cfg.JWTExpiry)
	urlValidator := service.NewURLValidator()
	monitorService := service.NewMonitorService(monitors, urlValidator)
	authHandler := handler.NewAuthHandler(authService)
	monitorHandler := handler.NewMonitorHandler(monitorService)
	healthHandler := handler.NewHealthHandler(db)

	authLimiter := middleware.NewRateLimiter(10, time.Minute)
	router := chi.NewRouter()
	router.Use(middleware.CORS(cfg.CORSAllowedOrigins))
	router.Get("/api/v1/health", healthHandler.Get)
	router.With(authLimiter.Middleware).Post("/api/v1/auth/register", authHandler.Register)
	router.With(authLimiter.Middleware).Post("/api/v1/auth/login", authHandler.Login)
	router.Group(func(protected chi.Router) {
		protected.Use(middleware.Auth([]byte(cfg.JWTSecret)))
		protected.Get("/api/v1/auth/me", authHandler.Me)
		protected.Get("/api/v1/monitors", monitorHandler.List)
		protected.Post("/api/v1/monitors", monitorHandler.Create)
		protected.Get("/api/v1/monitors/{id}", monitorHandler.Get)
		protected.Put("/api/v1/monitors/{id}", monitorHandler.Update)
		protected.Delete("/api/v1/monitors/{id}", monitorHandler.Delete)
	})

	server := &http.Server{
		Addr:              net.JoinHostPort("", cfg.AppPort),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("NetPulse API listening", "address", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("HTTP server: %w", err)
	case <-signalCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			if closeErr := server.Close(); closeErr != nil {
				return fmt.Errorf("shutdown HTTP server: %w (force close: %v)", err, closeErr)
			}
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}
		if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server shutdown: %w", err)
		}
		return nil
	}
}

func runMigrations(cfg config.Config) error {
	driverCfg := mysqlDriver.NewConfig()
	driverCfg.User = cfg.DBUser
	driverCfg.Passwd = cfg.DBPassword
	driverCfg.Net = "tcp"
	driverCfg.Addr = net.JoinHostPort(cfg.DBHost, cfg.DBPort)
	driverCfg.DBName = cfg.DBName
	driverCfg.ParseTime = true
	driverCfg.MultiStatements = true

	db, err := sql.Open("mysql", driverCfg.FormatDSN())
	if err != nil {
		return fmt.Errorf("open migration database connection: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("close migration database", "error", err)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping migration database: %w", err)
	}

	migrationDriver, err := mysqlMigrate.WithInstance(db, &mysqlMigrate.Config{
		DatabaseName:    cfg.DBName,
		MigrationsTable: "schema_migrations",
	})
	if err != nil {
		return fmt.Errorf("create MySQL migration driver: %w", err)
	}
	migrations, err := migrate.NewWithDatabaseInstance("file://migrations", "mysql", migrationDriver)
	if err != nil {
		if closeErr := migrationDriver.Close(); closeErr != nil {
			return fmt.Errorf("create migration runner: %w (close driver: %v)", err, closeErr)
		}
		return fmt.Errorf("create migration runner: %w", err)
	}

	upErr := migrations.Up()
	if upErr != nil && !errors.Is(upErr, migrate.ErrNoChange) {
		if sourceErr, databaseErr := migrations.Close(); sourceErr != nil || databaseErr != nil {
			return fmt.Errorf("apply migrations: %w (close source: %v, close database: %v)", upErr, sourceErr, databaseErr)
		}
		return fmt.Errorf("apply migrations: %w", upErr)
	}
	if sourceErr, databaseErr := migrations.Close(); sourceErr != nil || databaseErr != nil {
		return fmt.Errorf("close migration runner (source: %v, database: %v)", sourceErr, databaseErr)
	}
	slog.Info("database migrations are up to date")
	return nil
}
