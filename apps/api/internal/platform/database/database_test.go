package database

import "testing"

func TestConfigValidateRejectsEmptyURL(t *testing.T) {
	cfg := Config{}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error")
	}
}

func TestConfigValidateAcceptsPostgresURL(t *testing.T) {
	cfg := Config{URL: "postgres://postgres:postgres@localhost:5433/panda_meet?sslmode=disable"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}
