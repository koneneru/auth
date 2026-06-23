package main

import (
	"context"

	"github.com/koneneru/auth/internal/app"
	"github.com/koneneru/auth/internal/config"
	"github.com/koneneru/auth/internal/logger"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	l := logger.New(cfg)

	application := app.New(&l, cfg)

	if err := application.Run(ctx); err != nil {
		l.Fatal().Err(err).Msg("error")
	}
}
