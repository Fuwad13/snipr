package main

import (
	"context"
	"time"

	"github.com/Fuwad13/snip/internal/env"
	"github.com/Fuwad13/snip/internal/jsonx"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

const version = "1.1.0"

//	@title			SNIP API
//	@description	API for SNIP URL shortener service

//	@contact.name	SNIP API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	snipurl@gmail.com

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

//	@BasePath	/v1

// @securityDefinitions.apikey	ApiKeyAuth
// @in							header
// @name						Authorization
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
		apiURL: env.GetString("EXTERNAL_URL", "localhost:8080"),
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
	app := application{
		config:   cfg,
		logger:   logger,
		db:       pool,
		validate: jsonx.NewValidator(),
	}

	if err := app.run(app.mount()); err != nil {
		logger.Fatalw("Failed to start server", "error", err)
	}
}
