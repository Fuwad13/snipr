package main

import (
	"github.com/Fuwad13/snip/internal/env"
	"go.uber.org/zap"
)

func main() {
	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
		env:  env.GetString("ENV", "development"),
		db:   dbConfig{},
	}

	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()

	app := application{
		config: cfg,
		logger: logger,
	}

	if err := app.run(app.mount()); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}
