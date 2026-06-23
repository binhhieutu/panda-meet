package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Env                    string `env:"APP_ENV" envDefault:"local"`
	HTTPAddr               string `env:"HTTP_ADDR" envDefault:":8080"`
	PublicURL              string `env:"PUBLIC_URL" envDefault:"http://127.0.0.1:8080"`
	DatabaseURL            string `env:"DATABASE_URL,required"`
	RedisURL               string `env:"REDIS_URL,required"`
	JWTSecret              string `env:"JWT_SECRET,required"`
	LiveKitURL             string `env:"LIVEKIT_URL"`
	LiveKitAPIKey          string `env:"LIVEKIT_API_KEY"`
	LiveKitAPISecret       string `env:"LIVEKIT_API_SECRET"`
	LiveKitTokenTTLSeconds int    `env:"LIVEKIT_TOKEN_TTL_SECONDS" envDefault:"3600"`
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

func (c Config) Validate() error {
	if strings.TrimSpace(c.HTTPAddr) == "" {
		return errors.New("HTTP_ADDR must not be empty")
	}
	if strings.TrimSpace(c.PublicURL) == "" {
		return errors.New("PUBLIC_URL must not be empty")
	}
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return errors.New("DATABASE_URL must not be empty")
	}
	if strings.TrimSpace(c.RedisURL) == "" {
		return errors.New("REDIS_URL must not be empty")
	}
	if len(c.JWTSecret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 characters")
	}
	liveKitURL := strings.TrimSpace(c.LiveKitURL)
	if liveKitURL == "" {
		return errors.New("LIVEKIT_URL must not be empty")
	}
	if err := validateLiveKitURL(liveKitURL); err != nil {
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

func validateLiveKitURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("LIVEKIT_URL must be a valid URL: %w", err)
	}
	if parsed.Scheme != "ws" && parsed.Scheme != "wss" {
		return errors.New("LIVEKIT_URL scheme must be ws or wss")
	}
	if parsed.Host == "" {
		return errors.New("LIVEKIT_URL host must not be empty")
	}
	return nil
}
