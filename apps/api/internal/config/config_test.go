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

func TestLoadDefaultsDatabasePoolConfig(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.DBMaxOpenConns != 70 {
		t.Fatalf("DBMaxOpenConns = %d, want 70", cfg.DBMaxOpenConns)
	}
	if cfg.DBMaxIdleConns != 20 {
		t.Fatalf("DBMaxIdleConns = %d, want 20", cfg.DBMaxIdleConns)
	}
	if cfg.DBConnMaxLifetimeSeconds != 1800 {
		t.Fatalf("DBConnMaxLifetimeSeconds = %d, want 1800", cfg.DBConnMaxLifetimeSeconds)
	}
	if cfg.DBConnMaxIdleTimeSeconds != 300 {
		t.Fatalf("DBConnMaxIdleTimeSeconds = %d, want 300", cfg.DBConnMaxIdleTimeSeconds)
	}
}

func TestLoadUsesDatabasePoolEnvironment(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("DB_MAX_OPEN_CONNS", "42")
	t.Setenv("DB_MAX_IDLE_CONNS", "11")
	t.Setenv("DB_CONN_MAX_LIFETIME_SECONDS", "900")
	t.Setenv("DB_CONN_MAX_IDLE_TIME_SECONDS", "120")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.DBMaxOpenConns != 42 {
		t.Fatalf("DBMaxOpenConns = %d, want 42", cfg.DBMaxOpenConns)
	}
	if cfg.DBMaxIdleConns != 11 {
		t.Fatalf("DBMaxIdleConns = %d, want 11", cfg.DBMaxIdleConns)
	}
	if cfg.DBConnMaxLifetimeSeconds != 900 {
		t.Fatalf("DBConnMaxLifetimeSeconds = %d, want 900", cfg.DBConnMaxLifetimeSeconds)
	}
	if cfg.DBConnMaxIdleTimeSeconds != 120 {
		t.Fatalf("DBConnMaxIdleTimeSeconds = %d, want 120", cfg.DBConnMaxIdleTimeSeconds)
	}
}

func TestValidateDefaultsLiveKitServerURL(t *testing.T) {
	cfg := validConfig()
	cfg.LiveKitServerURL = ""

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if cfg.LiveKitServerURL != cfg.LiveKitURL {
		t.Fatalf("LiveKitServerURL = %q, want %q", cfg.LiveKitServerURL, cfg.LiveKitURL)
	}
}

func TestValidateRejectsInvalidBaseConfig(t *testing.T) {
	tests := map[string]func(*Config){
		"short jwt secret":           func(cfg *Config) { cfg.JWTSecret = "short" },
		"missing livekit url":        func(cfg *Config) { cfg.LiveKitURL = " " },
		"malformed livekit url":      func(cfg *Config) { cfg.LiveKitURL = "://livekit:7880" },
		"missing livekit host":       func(cfg *Config) { cfg.LiveKitURL = "ws://" },
		"invalid livekit scheme":     func(cfg *Config) { cfg.LiveKitURL = "http://livekit:7880" },
		"missing livekit api key":    func(cfg *Config) { cfg.LiveKitAPIKey = " " },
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

func TestValidateRejectsInvalidDatabasePoolConfig(t *testing.T) {
	tests := map[string]func(*Config){
		"non-positive max open":        func(cfg *Config) { cfg.DBMaxOpenConns = 0 },
		"negative max idle":            func(cfg *Config) { cfg.DBMaxIdleConns = -1 },
		"idle greater than open":       func(cfg *Config) { cfg.DBMaxOpenConns = 10; cfg.DBMaxIdleConns = 11 },
		"negative connection lifetime": func(cfg *Config) { cfg.DBConnMaxLifetimeSeconds = -1 },
		"negative connection idle":     func(cfg *Config) { cfg.DBConnMaxIdleTimeSeconds = -1 },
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
