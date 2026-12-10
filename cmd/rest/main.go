package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/config"
	"pmt-technical/internal/db"
	"pmt-technical/internal/modules/subscribers"
	subsHandler "pmt-technical/internal/modules/subscribers/handler"
	"pmt-technical/internal/modules/usages"
	usageHandler "pmt-technical/internal/modules/usages/handler"
	"pmt-technical/internal/server"
)

const (
	postgresConnectTimeout   = 5 * time.Second
	postgresStatementTimeout = 5 * time.Second
	httpReadHeaderTimeout    = 5 * time.Second
	httpReadTimeout          = 10 * time.Second
	httpWriteTimeout         = 15 * time.Second
	httpIdleTimeout          = 60 * time.Second
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := db.Open(context.Background(), db.Config{
		URL:              cfg.DatabaseURL,
		ConnectTimeout:   postgresConnectTimeout,
		StatementTimeout: postgresStatementTimeout,
	})
	if err != nil {
		return err
	}
	defer pool.Close()

	subsUseCase := subscribers.NewUseCase(subscribers.NewRepo(pool))
	subsHandler := subsHandler.NewHandler(subsUseCase)
	usageUseCase := usages.NewUseCase(usages.NewRepo(pool))
	usageHandler := usageHandler.NewHandler(usageUseCase)

	router := gin.Default()
	if cfg.Environment == "dev" {
		if err := router.SetTrustedProxies(nil); err != nil {
			return err
		}
	}
	api := router.Group("/api")
	subsHandler.RegisterRoutes(api)
	usageHandler.RegisterRoutes(api)
	server.RegisterFrontend(router, os.DirFS("web/dist"))

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: httpReadHeaderTimeout,
		ReadTimeout:       httpReadTimeout,
		WriteTimeout:      httpWriteTimeout,
		IdleTimeout:       httpIdleTimeout,
	}
	return server.Run(srv)
}
