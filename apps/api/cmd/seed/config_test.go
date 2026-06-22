package main

import "testing"

func TestLoadConfigRejectsMissingDemoSeedOptIn(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable")
	t.Setenv("PANDA_ALLOW_DEMO_SEED", "")

	_, err := loadConfig()
	if err == nil {
		t.Fatal("loadConfig() error = nil, want missing opt-in error")
	}
}

func TestLoadConfigRequiresOnlyDatabaseURLAndDemoSeedOptIn(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable")
	t.Setenv("PANDA_ALLOW_DEMO_SEED", "1")
	t.Setenv("REDIS_URL", "")
	t.Setenv("JWT_SECRET", "")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if cfg.DatabaseURL == "" {
		t.Fatal("DatabaseURL is empty")
	}
}
