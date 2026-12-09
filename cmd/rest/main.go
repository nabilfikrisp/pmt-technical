package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/config"
	"pmt-technical/internal/modules/subscribers"
	subsHandler "pmt-technical/internal/modules/subscribers/handler"
	subsInMemRepo "pmt-technical/internal/modules/subscribers/repo/memory"
	"pmt-technical/internal/modules/usages"
	usageHandler "pmt-technical/internal/modules/usages/handler"
	usageInMemRepo "pmt-technical/internal/modules/usages/repo/memory"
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

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
