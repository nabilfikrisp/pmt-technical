package config

import (
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type (
	Config struct {
		App      app
		HTTP     http
		PG       pg
		Snapshot snapshot
	}

	app struct {
		Environment string `env:"GO_ENV"`
	}

	http struct {
		Port               uint16        `env:"HTTP_PORT"                 envDefault:"8080"`
		ReadHeaderTimeout  time.Duration `env:"HTTP_READ_HEADER_TIMEOUT"  envDefault:"5s"`
		ReadTimeout        time.Duration `env:"HTTP_READ_TIMEOUT"         envDefault:"10s"`
		WriteTimeout       time.Duration `env:"HTTP_WRITE_TIMEOUT"        envDefault:"15s"`
		IdleTimeout        time.Duration `env:"HTTP_IDLE_TIMEOUT"         envDefault:"60s"`
		HealthCheckTimeout time.Duration `env:"HTTP_HEALTH_CHECK_TIMEOUT" envDefault:"1s"`
	}

	pg struct {
		URL              string        `env:"DATABASE_URL"`
		ConnectTimeout   time.Duration `env:"POSTGRES_CONNECT_TIMEOUT"   envDefault:"5s"`
		StatementTimeout time.Duration `env:"POSTGRES_STATEMENT_TIMEOUT" envDefault:"5s"`
	}

	snapshot struct {
		Dir string `env:"SNAPSHOT_DIR" envDefault:"snapshots"`
	}
)

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("process environment: %w", err)
	}
	return cfg, nil
}
