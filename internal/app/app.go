package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"pmt-technical/internal/config"
	"pmt-technical/internal/db"
	"pmt-technical/internal/logger"
	"pmt-technical/internal/modules/subscribers"
	subscriberHandler "pmt-technical/internal/modules/subscribers/handler"
	"pmt-technical/internal/modules/usages"
	usageHandler "pmt-technical/internal/modules/usages/handler"
	"pmt-technical/internal/server"
)

func Run(cfg config.Config) error {
	accessLog := logger.New(os.Stdout, "api")
	pool, err := db.Open(context.Background(), db.Config{
		URL:              cfg.PG.URL,
		ConnectTimeout:   cfg.PG.ConnectTimeout,
		StatementTimeout: cfg.PG.StatementTimeout,
	})
	if err != nil {
		return fmt.Errorf("app - Run - db.Open: %w", err)
	}
	defer pool.Close()

	router, err := newRouter(cfg, pool, accessLog)
	if err != nil {
		return fmt.Errorf("app - Run - newRouter: %w", err)
	}
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.HTTP.Port),
		Handler:           router,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}
	if err := server.Run(srv); err != nil {
		return fmt.Errorf("app - Run - server.Run: %w", err)
	}
	return nil
}

func newRouter(cfg config.Config, pool *pgxpool.Pool, accessLog *slog.Logger) (*gin.Engine, error) {
	router := gin.New()
	router.Use(server.AccessLog(accessLog), server.Recovery(accessLog))
	if cfg.App.Environment == "dev" {
		if err := router.SetTrustedProxies(nil); err != nil {
			return nil, fmt.Errorf("set trusted proxies: %w", err)
		}
	}

	api := router.Group("/api")
	router.GET(server.HealthPath, server.Health(pool, cfg.HTTP.HealthCheckTimeout))
	subscriberUseCase := subscribers.NewUseCase(subscribers.NewRepo(pool))
	subscriberHandler.NewHandler(subscriberUseCase).RegisterRoutes(api)
	usageUseCase := usages.NewUseCase(usages.NewRepo(pool))
	usageHandler.NewHandler(usageUseCase).RegisterRoutes(api)
	server.RegisterFrontend(router, os.DirFS("web/dist"))
	return router, nil
}
