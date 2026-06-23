package config

import "testing"

func TestLoadUsesEnvironment(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("PUBLIC_URL", "http://127.0.0.1:9090")
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/panda_meet?sslmode=disable")
	t.Setenv("REDIS_URL", "redis://localhost:6379/0")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("LIVEKIT_URL", "ws://127.0.0.1:7880")
	t.Setenv("LIVEKIT_API_KEY", "devkey")
	t.Setenv("LIVEKIT_API_SECRET", "devsecretdevsecretdevsecret12")
	t.Setenv("LIVEKIT_TOKEN_TTL_SECONDS", "1800")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Env != "test" {
		t.Fatalf("Env = %q, want test", cfg.Env)
	}
	if cfg.HTTPAddr != ":9090" {
		t.Fatalf("HTTPAddr = %q, want :9090", cfg.HTTPAddr)
	}
	if cfg.PublicURL != "http://127.0.0.1:9090" {
		t.Fatalf("PublicURL = %q", cfg.PublicURL)
	}
	if cfg.LiveKitURL != "ws://127.0.0.1:7880" {
		t.Fatalf("LiveKitURL = %q", cfg.LiveKitURL)
	}
	if cfg.LiveKitAPIKey != "devkey" {
		t.Fatalf("LiveKitAPIKey = %q", cfg.LiveKitAPIKey)
	}
	if cfg.LiveKitAPISecret != "devsecretdevsecretdevsecret12" {
		t.Fatalf("LiveKitAPISecret = %q", cfg.LiveKitAPISecret)
	}
	if cfg.LiveKitTokenTTLSeconds != 1800 {
		t.Fatalf("LiveKitTokenTTLSeconds = %d, want 1800", cfg.LiveKitTokenTTLSeconds)
	}
}

func TestLoadDefaultsLiveKitTokenTTL(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.LiveKitTokenTTLSeconds != 3600 {
		t.Fatalf("LiveKitTokenTTLSeconds = %d, want 3600", cfg.LiveKitTokenTTLSeconds)
	}
}

func TestValidateRejectsShortJWTSecret(t *testing.T) {
	cfg := validConfig()
	cfg.JWTSecret = "short"

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error")
	}
}

func TestValidateRejectsMissingLiveKitURL(t *testing.T) {
	cfg := validConfig()
	cfg.LiveKitURL = " "

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error")
	}
}

func TestValidateRejectsInvalidLiveKitURL(t *testing.T) {
	tests := map[string]string{
		"malformed url":  "://livekit:7880",
		"missing host":   "ws://",
		"invalid scheme": "http://livekit:7880",
	}

	for name, liveKitURL := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := validConfig()
			cfg.LiveKitURL = liveKitURL

			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want error")
			}
		})
	}
}

func TestValidateRejectsMissingLiveKitAPIKey(t *testing.T) {
	cfg := validConfig()
	cfg.LiveKitAPIKey = " "

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error")
	}
}

func TestValidateRejectsMissingLiveKitAPISecret(t *testing.T) {
	cfg := validConfig()
	cfg.LiveKitAPISecret = " "

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error")
	}
}

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "test")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("PUBLIC_URL", "http://127.0.0.1:9090")
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/panda_meet?sslmode=disable")
	t.Setenv("REDIS_URL", "redis://localhost:6379/0")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("LIVEKIT_URL", "ws://127.0.0.1:7880")
	t.Setenv("LIVEKIT_API_KEY", "devkey")
	t.Setenv("LIVEKIT_API_SECRET", "devsecretdevsecretdevsecret12")
}

func validConfig() Config {
	return Config{
		Env:                    "test",
		HTTPAddr:               ":8080",
		PublicURL:              "http://127.0.0.1:8080",
		DatabaseURL:            "postgres://postgres:postgres@localhost:5432/panda_meet?sslmode=disable",
		RedisURL:               "redis://localhost:6379/0",
		JWTSecret:              "01234567890123456789012345678901",
		LiveKitURL:             "ws://127.0.0.1:7880",
		LiveKitAPIKey:          "devkey",
		LiveKitAPISecret:       "devsecretdevsecretdevsecret12",
		LiveKitTokenTTLSeconds: 3600,
	}
}
