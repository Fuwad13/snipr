package main

import (
	"log/slog"
	"os"

	"github.com/Fuwad13/snip/internal/env"
)

func main() {
	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
		db:   dbConfig{},
	}

	api := application{
		config: cfg,
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := api.run(api.mount()); err != nil {
		slog.Error("Failed to start server", "error", err)
	}
}
