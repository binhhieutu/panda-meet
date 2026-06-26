package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Env                            string `env:"APP_ENV" envDefault:"local"`
	HTTPAddr                       string `env:"HTTP_ADDR" envDefault:":8080"`
	PublicURL                      string `env:"PUBLIC_URL" envDefault:"http://127.0.0.1:8080"`
	DatabaseURL                    string `env:"DATABASE_URL,required"`
	DBMaxOpenConns                 int    `env:"DB_MAX_OPEN_CONNS" envDefault:"70"`
	DBMaxIdleConns                 int    `env:"DB_MAX_IDLE_CONNS" envDefault:"20"`
	DBConnMaxLifetimeSeconds       int    `env:"DB_CONN_MAX_LIFETIME_SECONDS" envDefault:"1800"`
	DBConnMaxIdleTimeSeconds       int    `env:"DB_CONN_MAX_IDLE_TIME_SECONDS" envDefault:"300"`
	AuthLoginMaxConcurrent         int    `env:"AUTH_LOGIN_MAX_CONCURRENT" envDefault:"0"`
	AuthLoginQueueLimit            int    `env:"AUTH_LOGIN_QUEUE_LIMIT" envDefault:"96"`
	AuthLoginQueueTimeoutMillis    int    `env:"AUTH_LOGIN_QUEUE_TIMEOUT_MS" envDefault:"3000"`
	ChatEventWorkers               int    `env:"CHAT_EVENT_WORKERS" envDefault:"0"`
	ChatEventQueueSize             int    `env:"CHAT_EVENT_QUEUE_SIZE" envDefault:"1024"`
	ChatEventPublishTimeoutMillis  int    `env:"CHAT_EVENT_PUBLISH_TIMEOUT_MS" envDefault:"500"`
	ChatEventShutdownTimeoutMillis int    `env:"CHAT_EVENT_SHUTDOWN_TIMEOUT_MS" envDefault:"2000"`
	ChatRoomAccessCacheTTLMillis   int    `env:"CHAT_ROOM_ACCESS_CACHE_TTL_MS" envDefault:"2000"`
	ChatSendMaxConcurrent          int    `env:"CHAT_SEND_MAX_CONCURRENT" envDefault:"64"`
	RedisURL                       string `env:"REDIS_URL,required"`
	JWTSecret                      string `env:"JWT_SECRET,required"`
	LiveKitURL                     string `env:"LIVEKIT_URL"`
	LiveKitServerURL               string `env:"LIVEKIT_SERVER_URL"`
	LiveKitAPIKey                  string `env:"LIVEKIT_API_KEY"`
	LiveKitAPISecret               string `env:"LIVEKIT_API_SECRET"`
	LiveKitTokenTTLSeconds         int    `env:"LIVEKIT_TOKEN_TTL_SECONDS" envDefault:"3600"`
	S3Endpoint                     string `env:"S3_ENDPOINT"`
	S3PublicEndpoint               string `env:"S3_PUBLIC_ENDPOINT"`
	S3Region                       string `env:"S3_REGION" envDefault:"us-east-1"`
	S3Bucket                       string `env:"S3_BUCKET"`
	S3AccessKey                    string `env:"S3_ACCESS_KEY"`
	S3SecretKey                    string `env:"S3_SECRET_KEY"`
	S3ForcePathStyle               bool   `env:"S3_FORCE_PATH_STYLE" envDefault:"true"`
	S3PresignTTLSeconds            int    `env:"S3_PRESIGN_TTL_SECONDS" envDefault:"900"`
}

func Load() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse environment: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c *Config) applyDerivedDefaults() {
	if strings.TrimSpace(c.LiveKitServerURL) == "" {
		c.LiveKitServerURL = c.LiveKitURL
	}
}

func (c *Config) Validate() error {
	c.applyDerivedDefaults()
	if strings.TrimSpace(c.HTTPAddr) == "" {
		return errors.New("HTTP_ADDR must not be empty")
	}
	if strings.TrimSpace(c.PublicURL) == "" {
		return errors.New("PUBLIC_URL must not be empty")
	}
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return errors.New("DATABASE_URL must not be empty")
	}
	if err := validateDatabasePoolConfig(*c); err != nil {
		return err
	}
	if err := validateAuthLoginBackpressureConfig(*c); err != nil {
		return err
	}
	if err := validateChatEventConfig(*c); err != nil {
		return err
	}
	if strings.TrimSpace(c.RedisURL) == "" {
		return errors.New("REDIS_URL must not be empty")
	}
	if len(c.JWTSecret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 characters")
	}
	if err := validateLiveKitConfig(*c); err != nil {
		return err
	}
	return validateStorageConfig(*c)
}

func validateDatabasePoolConfig(c Config) error {
	if c.DBMaxOpenConns <= 0 {
		return errors.New("DB_MAX_OPEN_CONNS must be positive")
	}
	if c.DBMaxIdleConns < 0 {
		return errors.New("DB_MAX_IDLE_CONNS must be non-negative")
	}
	if c.DBMaxIdleConns > c.DBMaxOpenConns {
		return errors.New("DB_MAX_IDLE_CONNS must be less than or equal to DB_MAX_OPEN_CONNS")
	}
	if c.DBConnMaxLifetimeSeconds < 0 {
		return errors.New("DB_CONN_MAX_LIFETIME_SECONDS must be non-negative")
	}
	if c.DBConnMaxIdleTimeSeconds < 0 {
		return errors.New("DB_CONN_MAX_IDLE_TIME_SECONDS must be non-negative")
	}
	return nil
}

func validateAuthLoginBackpressureConfig(c Config) error {
	if c.AuthLoginMaxConcurrent < 0 {
		return errors.New("AUTH_LOGIN_MAX_CONCURRENT must be non-negative")
	}
	if c.AuthLoginQueueLimit < 0 {
		return errors.New("AUTH_LOGIN_QUEUE_LIMIT must be non-negative")
	}
	if c.AuthLoginQueueTimeoutMillis < 0 {
		return errors.New("AUTH_LOGIN_QUEUE_TIMEOUT_MS must be non-negative")
	}
	return nil
}

func validateChatEventConfig(c Config) error {
	if c.ChatEventWorkers < 0 {
		return errors.New("CHAT_EVENT_WORKERS must be non-negative")
	}
	if c.ChatEventQueueSize <= 0 {
		return errors.New("CHAT_EVENT_QUEUE_SIZE must be positive")
	}
	if c.ChatEventPublishTimeoutMillis < 0 {
		return errors.New("CHAT_EVENT_PUBLISH_TIMEOUT_MS must be non-negative")
	}
	if c.ChatEventShutdownTimeoutMillis < 0 {
		return errors.New("CHAT_EVENT_SHUTDOWN_TIMEOUT_MS must be non-negative")
	}
	if c.ChatRoomAccessCacheTTLMillis < 0 {
		return errors.New("CHAT_ROOM_ACCESS_CACHE_TTL_MS must be non-negative")
	}
	if c.ChatSendMaxConcurrent < 0 {
		return errors.New("CHAT_SEND_MAX_CONCURRENT must be non-negative")
	}
	return nil
}

func validateLiveKitConfig(c Config) error {
	if err := validateWebSocketURL("LIVEKIT_URL", c.LiveKitURL); err != nil {
		return err
	}
	serverURL := c.LiveKitServerURL
	if strings.TrimSpace(serverURL) == "" {
		serverURL = c.LiveKitURL
	}
	if err := validateWebSocketURL("LIVEKIT_SERVER_URL", serverURL); err != nil {
		return err
	}
	if strings.TrimSpace(c.LiveKitAPIKey) == "" {
		return errors.New("LIVEKIT_API_KEY must not be empty")
	}
	if strings.TrimSpace(c.LiveKitAPISecret) == "" {
		return errors.New("LIVEKIT_API_SECRET must not be empty")
	}
	if c.LiveKitTokenTTLSeconds <= 0 {
		return errors.New("LIVEKIT_TOKEN_TTL_SECONDS must be positive")
	}
	return nil
}

func validateStorageConfig(c Config) error {
	if err := validateHTTPURL("S3_ENDPOINT", c.S3Endpoint); err != nil {
		return err
	}
	if err := validateHTTPURL("S3_PUBLIC_ENDPOINT", c.S3PublicEndpoint); err != nil {
		return err
	}
	if strings.TrimSpace(c.S3Region) == "" {
		return errors.New("S3_REGION must not be empty")
	}
	if strings.TrimSpace(c.S3Bucket) == "" {
		return errors.New("S3_BUCKET must not be empty")
	}
	if strings.TrimSpace(c.S3AccessKey) == "" {
		return errors.New("S3_ACCESS_KEY must not be empty")
	}
	if strings.TrimSpace(c.S3SecretKey) == "" {
		return errors.New("S3_SECRET_KEY must not be empty")
	}
	if c.S3PresignTTLSeconds <= 0 {
		return errors.New("S3_PRESIGN_TTL_SECONDS must be positive")
	}
	return nil
}

func validateWebSocketURL(name, raw string) error {
	parsed, err := parseNamedURL(name, raw)
	if err != nil {
		return err
	}
	if parsed.Scheme != "ws" && parsed.Scheme != "wss" {
		return fmt.Errorf("%s scheme must be ws or wss", name)
	}
	return nil
}

func validateHTTPURL(name, raw string) error {
	parsed, err := parseNamedURL(name, raw)
	if err != nil {
		return err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("%s scheme must be http or https", name)
	}
	return nil
}

func parseNamedURL(name, raw string) (*url.URL, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil, fmt.Errorf("%s must not be empty", name)
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("%s must be a valid URL: %w", name, err)
	}
	if parsed.Host == "" {
		return nil, fmt.Errorf("%s host must not be empty", name)
	}
	return parsed, nil
}
