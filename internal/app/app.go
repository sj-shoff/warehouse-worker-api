package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog"

	"warehouse-worker-api/internal/config"
	authH "warehouse-worker-api/internal/http-server/handler/auth"
	operationtypeH "warehouse-worker-api/internal/http-server/handler/operationtype"
	positionH "warehouse-worker-api/internal/http-server/handler/position"
	shiftH "warehouse-worker-api/internal/http-server/handler/shift"
	statisticsH "warehouse-worker-api/internal/http-server/handler/statistics"
	userH "warehouse-worker-api/internal/http-server/handler/user"
	warehouseoperationH "warehouse-worker-api/internal/http-server/handler/warehouseoperation"
	warehousezoneH "warehouse-worker-api/internal/http-server/handler/warehousezone"
	workerH "warehouse-worker-api/internal/http-server/handler/worker"
	"warehouse-worker-api/internal/http-server/router"
	operationtypeRepo "warehouse-worker-api/internal/repository/operationtype/postgres"
	positionRepo "warehouse-worker-api/internal/repository/position/postgres"
	shiftRepo "warehouse-worker-api/internal/repository/shift/postgres"
	statisticsRepo "warehouse-worker-api/internal/repository/statistics/postgres"
	userRepo "warehouse-worker-api/internal/repository/user/postgres"
	warehouseoperationRepo "warehouse-worker-api/internal/repository/warehouseoperation/postgres"
	warehousezoneRepo "warehouse-worker-api/internal/repository/warehousezone/postgres"
	workerRepo "warehouse-worker-api/internal/repository/worker/postgres"
	"warehouse-worker-api/internal/retry"
	operationtypeUC "warehouse-worker-api/internal/usecase/operationtype"
	positionUC "warehouse-worker-api/internal/usecase/position"
	shiftUC "warehouse-worker-api/internal/usecase/shift"
	statisticsUC "warehouse-worker-api/internal/usecase/statistics"
	userUC "warehouse-worker-api/internal/usecase/user"
	warehouseoperationUC "warehouse-worker-api/internal/usecase/warehouseoperation"
	warehousezoneUC "warehouse-worker-api/internal/usecase/warehousezone"
	workerUC "warehouse-worker-api/internal/usecase/worker"
	jwtpkg "warehouse-worker-api/pkg/jwt"
)

type App struct {
	server *http.Server
	cfg    *config.Config
	db     *pgxpool.Pool
	log    zerolog.Logger
}

func New(cfg *config.Config, log zerolog.Logger) (*App, error) {
	db, err := connectDB(cfg, log)
	if err != nil {
		return nil, err
	}
	if err := runMigrations(db, log); err != nil {
		return nil, err
	}

	jwtManager := jwtpkg.New(cfg.Auth.JWTSecret, cfg.Auth.TokenTTL)

	workers := workerRepo.New(db)
	users := userRepo.New(db)
	positions := positionRepo.New(db)
	zones := warehousezoneRepo.New(db)
	shifts := shiftRepo.New(db)
	operationTypes := operationtypeRepo.New(db)
	operations := warehouseoperationRepo.New(db)
	stats := statisticsRepo.New(db)

	workerUsecase := workerUC.New(workers, log)
	userUsecase := userUC.New(users, jwtManager, log)
	positionUsecase := positionUC.New(positions, log)
	zoneUsecase := warehousezoneUC.New(zones, log)
	shiftUsecase := shiftUC.New(shifts, log)
	operationTypeUsecase := operationtypeUC.New(operationTypes, log)
	operationUsecase := warehouseoperationUC.New(operations, log)
	statisticsUsecase := statisticsUC.New(stats, log)

	if err := userUsecase.EnsureAdmin(context.Background(), cfg.Auth.InitialAdmin, cfg.Auth.InitialPassword); err != nil {
		return nil, fmt.Errorf("ensure initial admin: %w", err)
	}

	engine := router.New(
		log,
		jwtManager,
		authH.New(userUsecase),
		userH.New(userUsecase),
		workerH.New(workerUsecase),
		positionH.New(positionUsecase),
		warehousezoneH.New(zoneUsecase),
		shiftH.New(shiftUsecase),
		operationtypeH.New(operationTypeUsecase),
		warehouseoperationH.New(operationUsecase),
		statisticsH.New(statisticsUsecase),
	)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      engine,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	return &App{server: server, cfg: cfg, db: db, log: log}, nil
}

func (a *App) Run() error {
	go func() {
		a.log.Info().Str("addr", a.server.Addr).Msg("http server started")
		if err := a.server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			a.log.Fatal().Err(err).Msg("http server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	a.log.Info().Str("signal", sig.String()).Msg("shutting down")
	return a.shutdown()
}

func (a *App) shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.ShutdownTimeout)
	defer cancel()

	if err := a.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown server: %w", err)
	}
	a.db.Close()
	return nil
}

func connectDB(cfg *config.Config, log zerolog.Logger) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL())
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Database.MaxConnectionRetries)*cfg.Database.ConnectionTimeout)
	defer cancel()

	var db *pgxpool.Pool
	err = retry.DoContext(ctx, cfg.RetryStrategy(), func() error {
		var innerErr error
		db, innerErr = pgxpool.NewWithConfig(ctx, poolCfg)
		if innerErr != nil {
			return innerErr
		}
		if innerErr = db.Ping(ctx); innerErr != nil {
			db.Close()
			return innerErr
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	log.Info().Str("host", cfg.Database.Host).Msg("database connected")
	return db, nil
}

func runMigrations(pool *pgxpool.Pool, log zerolog.Logger) error {
	db := stdlib.OpenDBFromPool(pool)

	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	if err := goose.Up(db, "migrations"); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	log.Info().Msg("migrations applied")
	return nil
}
