package config

import "testing"

func TestLoadUsesEnvironment(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("PUBLIC_URL", "http://127.0.0.1:9090")
	t.Setenv("LIVEKIT_SERVER_URL", "wss://livekit.example.test")
	t.Setenv("LIVEKIT_TOKEN_TTL_SECONDS", "1800")
	t.Setenv("S3_REGION", "ap-southeast-1")
	t.Setenv("S3_FORCE_PATH_STYLE", "false")
	t.Setenv("S3_PRESIGN_TTL_SECONDS", "300")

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
	if cfg.LiveKitServerURL != "wss://livekit.example.test" {
		t.Fatalf("LiveKitServerURL = %q", cfg.LiveKitServerURL)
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
	if cfg.S3Endpoint != "http://minio:9000" {
		t.Fatalf("S3Endpoint = %q", cfg.S3Endpoint)
	}
	if cfg.S3PublicEndpoint != "http://127.0.0.1:9000" {
		t.Fatalf("S3PublicEndpoint = %q", cfg.S3PublicEndpoint)
	}
	if cfg.S3Region != "ap-southeast-1" {
		t.Fatalf("S3Region = %q", cfg.S3Region)
	}
	if cfg.S3Bucket != "panda-recordings" {
		t.Fatalf("S3Bucket = %q", cfg.S3Bucket)
	}
	if cfg.S3AccessKey != "pandaadmin" {
		t.Fatalf("S3AccessKey = %q", cfg.S3AccessKey)
	}
	if cfg.S3SecretKey != "PandaMeet123!" {
		t.Fatalf("S3SecretKey = %q", cfg.S3SecretKey)
	}
	if cfg.S3ForcePathStyle {
		t.Fatal("S3ForcePathStyle = true, want false")
	}
	if cfg.S3PresignTTLSeconds != 300 {
		t.Fatalf("S3PresignTTLSeconds = %d, want 300", cfg.S3PresignTTLSeconds)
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

func TestLoadDefaultsRecordingStorageConfig(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.LiveKitServerURL != cfg.LiveKitURL {
		t.Fatalf("LiveKitServerURL = %q, want %q", cfg.LiveKitServerURL, cfg.LiveKitURL)
	}
	if cfg.S3Region != "us-east-1" {
		t.Fatalf("S3Region = %q, want us-east-1", cfg.S3Region)
	}
	if !cfg.S3ForcePathStyle {
		t.Fatal("S3ForcePathStyle = false, want true")
	}
	if cfg.S3PresignTTLSeconds != 900 {
		t.Fatalf("S3PresignTTLSeconds = %d, want 900", cfg.S3PresignTTLSeconds)
	}
}

func TestValidateRejectsInvalidBaseConfig(t *testing.T) {
	tests := map[string]func(*Config){
		"short jwt secret":          func(cfg *Config) { cfg.JWTSecret = "short" },
		"missing livekit url":       func(cfg *Config) { cfg.LiveKitURL = " " },
		"malformed livekit url":     func(cfg *Config) { cfg.LiveKitURL = "://livekit:7880" },
		"missing livekit host":      func(cfg *Config) { cfg.LiveKitURL = "ws://" },
		"invalid livekit scheme":    func(cfg *Config) { cfg.LiveKitURL = "http://livekit:7880" },
		"missing livekit api key":   func(cfg *Config) { cfg.LiveKitAPIKey = " " },
		"missing livekit api secret": func(cfg *Config) { cfg.LiveKitAPISecret = " " },
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := validConfig()
			mutate(&cfg)

			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want error")
			}
		})
	}
}

func TestValidateRejectsInvalidRecordingStorageConfig(t *testing.T) {
	tests := map[string]func(*Config){
		"invalid livekit server scheme": func(cfg *Config) { cfg.LiveKitServerURL = "http://livekit:7880" },
		"missing livekit server host":   func(cfg *Config) { cfg.LiveKitServerURL = "ws://" },
		"missing s3 endpoint":           func(cfg *Config) { cfg.S3Endpoint = " " },
		"invalid s3 endpoint scheme":    func(cfg *Config) { cfg.S3Endpoint = "ftp://minio:9000" },
		"missing s3 public endpoint":    func(cfg *Config) { cfg.S3PublicEndpoint = " " },
		"invalid s3 public endpoint":    func(cfg *Config) { cfg.S3PublicEndpoint = "ws://127.0.0.1:9000" },
		"missing s3 region":             func(cfg *Config) { cfg.S3Region = " " },
		"missing s3 bucket":             func(cfg *Config) { cfg.S3Bucket = " " },
		"missing s3 access key":         func(cfg *Config) { cfg.S3AccessKey = " " },
		"missing s3 secret key":         func(cfg *Config) { cfg.S3SecretKey = " " },
		"non-positive presign ttl":      func(cfg *Config) { cfg.S3PresignTTLSeconds = 0 },
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := validConfig()
			mutate(&cfg)

			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want error")
			}
		})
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
	t.Setenv("S3_ENDPOINT", "http://minio:9000")
	t.Setenv("S3_PUBLIC_ENDPOINT", "http://127.0.0.1:9000")
	t.Setenv("S3_BUCKET", "panda-recordings")
	t.Setenv("S3_ACCESS_KEY", "pandaadmin")
	t.Setenv("S3_SECRET_KEY", "PandaMeet123!")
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
		LiveKitServerURL:       "ws://livekit:7880",
		LiveKitAPIKey:          "devkey",
		LiveKitAPISecret:       "devsecretdevsecretdevsecret12",
		LiveKitTokenTTLSeconds: 3600,
		S3Endpoint:             "http://minio:9000",
		S3PublicEndpoint:       "http://127.0.0.1:9000",
		S3Region:               "us-east-1",
		S3Bucket:               "panda-recordings",
		S3AccessKey:            "pandaadmin",
		S3SecretKey:            "PandaMeet123!",
		S3ForcePathStyle:       true,
		S3PresignTTLSeconds:    900,
	}
}
