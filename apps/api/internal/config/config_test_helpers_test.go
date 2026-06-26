package config

import "testing"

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
		Env:                            "test",
		HTTPAddr:                       ":8080",
		PublicURL:                      "http://127.0.0.1:8080",
		DatabaseURL:                    "postgres://postgres:postgres@localhost:5432/panda_meet?sslmode=disable",
		DBMaxOpenConns:                 70,
		DBMaxIdleConns:                 20,
		DBConnMaxLifetimeSeconds:       1800,
		DBConnMaxIdleTimeSeconds:       300,
		AuthLoginMaxConcurrent:         0,
		AuthLoginQueueLimit:            96,
		AuthLoginQueueTimeoutMillis:    3000,
		ChatEventWorkers:               0,
		ChatEventQueueSize:             1024,
		ChatEventPublishTimeoutMillis:  500,
		ChatEventShutdownTimeoutMillis: 2000,
		ChatRoomAccessCacheTTLMillis:   2000,
		ChatSendMaxConcurrent:          64,
		RedisURL:                       "redis://localhost:6379/0",
		JWTSecret:                      "01234567890123456789012345678901",
		LiveKitURL:                     "ws://127.0.0.1:7880",
		LiveKitServerURL:               "ws://livekit:7880",
		LiveKitAPIKey:                  "devkey",
		LiveKitAPISecret:               "devsecretdevsecretdevsecret12",
		LiveKitTokenTTLSeconds:         3600,
		S3Endpoint:                     "http://minio:9000",
		S3PublicEndpoint:               "http://127.0.0.1:9000",
		S3Region:                       "us-east-1",
		S3Bucket:                       "panda-recordings",
		S3AccessKey:                    "pandaadmin",
		S3SecretKey:                    "PandaMeet123!",
		S3ForcePathStyle:               true,
		S3PresignTTLSeconds:            900,
	}
}
