package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/config"
	"pmt-technical/internal/modules/subscribers"
	subsHandler "pmt-technical/internal/modules/subscribers/handler"
	subsInMemRepo "pmt-technical/internal/modules/subscribers/repo/memory"
	"pmt-technical/internal/modules/usages"
	usageHandler "pmt-technical/internal/modules/usages/handler"
	usageInMemRepo "pmt-technical/internal/modules/usages/repo/memory"
	"pmt-technical/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	subsRepo := subsInMemRepo.NewRepo(subscribers.InitialSubscribers())
	subsUseCase := subscribers.NewUseCase(subsRepo)
	subsHandler := subsHandler.NewHandler(subsUseCase)
	usageRepo := usageInMemRepo.NewRepo(usages.InitialUsages())
	usageUseCase := usages.NewUseCase(usageRepo)
	usageHandler := usageHandler.NewHandler(usageUseCase)

	router := gin.Default()
	if cfg.Environment == "dev" {
		if err := router.SetTrustedProxies(nil); err != nil {
			log.Fatal(err)
		}
	}
	subsHandler.RegisterRoutes(router)
	usageHandler.RegisterRoutes(router)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if err := server.Run(srv); err != nil {
		log.Fatal(err)
	}
}
