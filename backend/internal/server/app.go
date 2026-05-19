package server

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aklesh-dev/artha/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	Router *gin.Engine
	DB     *pgxpool.Pool
	Cfg    *config.Config
}

func NewApp(cfg *config.Config, db *pgxpool.Pool) *App {
	app := &App{
		Cfg: cfg,
		DB:  db,
	}
	app.Router = setupRouter(cfg, db)
	return app
}

func (a *App) Run() {
	addr := ":" + a.Cfg.AppPort

	srv := &http.Server{
		Addr:    addr,
		Handler: a.Router,
	}

	// Graceful shutdown listener
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown")
	}
	slog.Info("Server exiting gracefully")
}
