package main

import (
	"os"

	"github.com/aklesh-dev/artha/internal/config"
	"github.com/aklesh-dev/artha/internal/database"
	"github.com/aklesh-dev/artha/internal/logger"
	"github.com/aklesh-dev/artha/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log := logger.New(cfg.LogLevel)
		log.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	pool, err := database.NewPostgresPool(cfg.DB)
	if err != nil {
		log := logger.New(cfg.LogLevel)
		log.Error("Failed to create database pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	server.NewApp(cfg, pool).Run()
}
