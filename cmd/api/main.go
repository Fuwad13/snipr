package main

import (
	"context"

	"github.com/Fuwad13/snip/internal/env"
	"github.com/jackc/pgx/v5"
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

	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		logger.Fatal("Unable to connect to database", zap.Error(err))
	}
	defer conn.Close(ctx)

	logger.Infow("Connected to database.")

	app := application{
		config: cfg,
		logger: logger,
		db: conn,
	}

	if err := app.run(app.mount()); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}
