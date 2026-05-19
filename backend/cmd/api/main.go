package main

import (
	"github.com/aklesh-dev/artha/internal/config"
	"github.com/aklesh-dev/artha/internal/database"
	"github.com/aklesh-dev/artha/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	pool, err := database.NewPostgresPool(cfg.DB)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	server.NewApp(cfg, pool).Run()
}
