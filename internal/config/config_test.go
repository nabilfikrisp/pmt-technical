package config

import (
	"testing"
	"time"
)

func TestLoadAppliesGroupedDefaultsAndOverrides(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GO_ENV", "dev")
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("POSTGRES_CONNECT_TIMEOUT", "8s")
	t.Setenv("HTTP_PORT", "9090")
	t.Setenv("HTTP_READ_TIMEOUT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.Environment != "dev" || cfg.PG.URL != "postgres://localhost/test" ||
		cfg.PG.ConnectTimeout != 8*time.Second {
		t.Fatal("application or database environment overrides were not loaded")
	}
	if cfg.HTTP.Port != 9090 || cfg.HTTP.ReadTimeout != 10*time.Second {
		t.Fatalf("unexpected HTTP settings: %+v", cfg.HTTP)
	}
}
