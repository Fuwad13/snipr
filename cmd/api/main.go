package main

import (
	"context"
	"reflect"
	"strings"
	"time"

	"github.com/Fuwad13/snip/internal/env"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	ctx := context.Background()

	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()

	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
		env:  env.GetString("ENV", "development"),
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING", "host=localhost port=5432 user=postgres password=postgres dbname=snip sslmode=disable"),
		},
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.db.dsn)
	if err != nil {
		logger.Fatalw("Unable to parse database config", "error", err)
	}

	poolCfg.MaxConns = 25
	poolCfg.MinConns = 5
	poolCfg.MaxConnLifetime = time.Hour
	poolCfg.MaxConnIdleTime = 30 * time.Minute
	poolCfg.HealthCheckPeriod = 1 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		logger.Fatalw("Unable to create database connection pool", "error", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Fatalw("Unable to ping database", "error", err)
	}

	logger.Infow("Connected to database pool.")
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
	app := application{
		config:   cfg,
		logger:   logger,
		db:       pool,
		validate: v,
	}

	if err := app.run(app.mount()); err != nil {
		logger.Fatalw("Failed to start server", "error", err)
	}
}
