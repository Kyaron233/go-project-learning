package config

import (
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	cfgPath := filepath.Join("..", "..", "config.yaml")

	t.Run("load from yaml", func(t *testing.T) {
		cfg, err := Load(cfgPath)
		if err != nil {
			t.Fatalf("Load() unexpected error: %v", err)
		}
		if cfg.App.Name != "go-tiktuk" || cfg.App.Port != 8000 {
			t.Errorf("unexpected app config: %+v", cfg.App)
		}
		if cfg.Database.Driver != "postgres" || cfg.Database.Host != "127.0.0.1" || cfg.Database.Port != 5432 {
			t.Errorf("unexpected database config: %+v", cfg.Database)
		}
		if cfg.Database.MaxIdleConns != 10 || cfg.Database.MaxOpenConns != 100 || cfg.Database.ConnMaxLifetime != 3600 {
			t.Errorf("unexpected pool config: %+v", cfg.Database)
		}
	})

	t.Run("env overrides yaml", func(t *testing.T) {
		t.Setenv("TIKTUK_APP__PORT", "9090")
		t.Setenv("TIKTUK_DATABASE__PASSWORD", "override-secret")
		t.Setenv("TIKTUK_DATABASE__MAX_IDLE_CONNS", "25")

		cfg, err := Load(cfgPath)
		if err != nil {
			t.Fatalf("Load() unexpected error: %v", err)
		}
		if cfg.App.Port != 9090 {
			t.Errorf("expected app.port=9090, got %d", cfg.App.Port)
		}
		if cfg.Database.Password != "override-secret" {
			t.Errorf("expected database.password=override-secret, got %q", cfg.Database.Password)
		}
		if cfg.Database.MaxIdleConns != 25 {
			t.Errorf("expected database.max_idle_conns=25, got %d", cfg.Database.MaxIdleConns)
		}
	})
}
