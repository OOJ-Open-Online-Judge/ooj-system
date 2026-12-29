package config_test

import (
	"ooj-system/internal/config"
	"testing"
)

func TestLoad(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("error while loading configs: %v", err)
	}
	t.Logf("cfg: %v", cfg)
}
