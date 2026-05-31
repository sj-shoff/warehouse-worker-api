package main

import (
	"warehouse-worker-api/internal/app"
	"warehouse-worker-api/internal/config"
	"warehouse-worker-api/pkg/logger/zlog"
)

func main() {
	zlog.Init()
	log := zlog.Logger

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	application, err := app.New(cfg, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create application")
	}

	if err := application.Run(); err != nil {
		log.Fatal().Err(err).Msg("failed to run application")
	}
}
