package main

import (
	"fmt"
	"os"

	"pmt-technical/internal/app"
	"pmt-technical/internal/config"
)

func main() {
	if err := run(); err != nil {
		reportExitErrors(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("app - run - config.Load: %w", err)
	}
	return app.Run(cfg)
}
