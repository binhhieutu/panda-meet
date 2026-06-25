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

func TestLoadDefaultsAuthLoginBackpressureConfig(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.AuthLoginMaxConcurrent != 0 {
		t.Fatalf("AuthLoginMaxConcurrent = %d, want 0", cfg.AuthLoginMaxConcurrent)
	}
	if cfg.AuthLoginQueueLimit != 96 {
		t.Fatalf("AuthLoginQueueLimit = %d, want 96", cfg.AuthLoginQueueLimit)
	}
	if cfg.AuthLoginQueueTimeoutMillis != 3000 {
		t.Fatalf("AuthLoginQueueTimeoutMillis = %d, want 3000", cfg.AuthLoginQueueTimeoutMillis)
	}
}

func TestLoadDefaultsChatEventConfig(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ChatEventWorkers != 0 {
		t.Fatalf("ChatEventWorkers = %d, want 0", cfg.ChatEventWorkers)
	}
	if cfg.ChatEventQueueSize != 1024 {
		t.Fatalf("ChatEventQueueSize = %d, want 1024", cfg.ChatEventQueueSize)
	}
	if cfg.ChatEventPublishTimeoutMillis != 500 {
		t.Fatalf("ChatEventPublishTimeoutMillis = %d, want 500", cfg.ChatEventPublishTimeoutMillis)
	}
	if cfg.ChatEventShutdownTimeoutMillis != 2000 {
		t.Fatalf("ChatEventShutdownTimeoutMillis = %d, want 2000", cfg.ChatEventShutdownTimeoutMillis)
	}
	if cfg.ChatRoomAccessCacheTTLMillis != 2000 {
		t.Fatalf("ChatRoomAccessCacheTTLMillis = %d, want 2000", cfg.ChatRoomAccessCacheTTLMillis)
	}
	if cfg.ChatSendMaxConcurrent != 64 {
		t.Fatalf("ChatSendMaxConcurrent = %d, want 64", cfg.ChatSendMaxConcurrent)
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

func TestLoadUsesAuthLoginBackpressureEnvironment(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("AUTH_LOGIN_MAX_CONCURRENT", "6")
	t.Setenv("AUTH_LOGIN_QUEUE_LIMIT", "96")
	t.Setenv("AUTH_LOGIN_QUEUE_TIMEOUT_MS", "1500")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.AuthLoginMaxConcurrent != 6 {
		t.Fatalf("AuthLoginMaxConcurrent = %d, want 6", cfg.AuthLoginMaxConcurrent)
	}
	if cfg.AuthLoginQueueLimit != 96 {
		t.Fatalf("AuthLoginQueueLimit = %d, want 96", cfg.AuthLoginQueueLimit)
	}
	if cfg.AuthLoginQueueTimeoutMillis != 1500 {
		t.Fatalf("AuthLoginQueueTimeoutMillis = %d, want 1500", cfg.AuthLoginQueueTimeoutMillis)
	}
}

func TestLoadUsesChatEventEnvironment(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("CHAT_EVENT_WORKERS", "4")
	t.Setenv("CHAT_EVENT_QUEUE_SIZE", "2048")
	t.Setenv("CHAT_EVENT_PUBLISH_TIMEOUT_MS", "750")
	t.Setenv("CHAT_EVENT_SHUTDOWN_TIMEOUT_MS", "3000")
	t.Setenv("CHAT_ROOM_ACCESS_CACHE_TTL_MS", "1500")
	t.Setenv("CHAT_SEND_MAX_CONCURRENT", "32")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ChatEventWorkers != 4 {
		t.Fatalf("ChatEventWorkers = %d, want 4", cfg.ChatEventWorkers)
	}
	if cfg.ChatEventQueueSize != 2048 {
		t.Fatalf("ChatEventQueueSize = %d, want 2048", cfg.ChatEventQueueSize)
	}
	if cfg.ChatEventPublishTimeoutMillis != 750 {
		t.Fatalf("ChatEventPublishTimeoutMillis = %d, want 750", cfg.ChatEventPublishTimeoutMillis)
	}
	if cfg.ChatEventShutdownTimeoutMillis != 3000 {
		t.Fatalf("ChatEventShutdownTimeoutMillis = %d, want 3000", cfg.ChatEventShutdownTimeoutMillis)
	}
	if cfg.ChatRoomAccessCacheTTLMillis != 1500 {
		t.Fatalf("ChatRoomAccessCacheTTLMillis = %d, want 1500", cfg.ChatRoomAccessCacheTTLMillis)
	}
	if cfg.ChatSendMaxConcurrent != 32 {
		t.Fatalf("ChatSendMaxConcurrent = %d, want 32", cfg.ChatSendMaxConcurrent)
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

func TestValidateRejectsInvalidAuthLoginBackpressureConfig(t *testing.T) {
	tests := map[string]func(*Config){
		"negative max concurrent": func(cfg *Config) { cfg.AuthLoginMaxConcurrent = -1 },
		"negative queue limit":    func(cfg *Config) { cfg.AuthLoginQueueLimit = -1 },
		"negative queue timeout":  func(cfg *Config) { cfg.AuthLoginQueueTimeoutMillis = -1 },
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

func TestValidateRejectsInvalidChatEventConfig(t *testing.T) {
	tests := map[string]func(*Config){
		"negative workers":          func(cfg *Config) { cfg.ChatEventWorkers = -1 },
		"non-positive queue size":   func(cfg *Config) { cfg.ChatEventQueueSize = 0 },
		"negative publish timeout":  func(cfg *Config) { cfg.ChatEventPublishTimeoutMillis = -1 },
		"negative shutdown timeout": func(cfg *Config) { cfg.ChatEventShutdownTimeoutMillis = -1 },
		"negative room cache ttl":   func(cfg *Config) { cfg.ChatRoomAccessCacheTTLMillis = -1 },
		"negative send max":         func(cfg *Config) { cfg.ChatSendMaxConcurrent = -1 },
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
