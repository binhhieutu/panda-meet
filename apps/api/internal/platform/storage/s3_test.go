package storage

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestNewPresignerRejectsInvalidConfig(t *testing.T) {
	tests := map[string]Config{
		"missing endpoint":        validConfigWith(func(cfg *Config) { cfg.Endpoint = "" }),
		"missing public endpoint": validConfigWith(func(cfg *Config) { cfg.PublicEndpoint = "" }),
		"invalid endpoint":        validConfigWith(func(cfg *Config) { cfg.Endpoint = "minio:9000" }),
		"invalid public endpoint": validConfigWith(func(cfg *Config) { cfg.PublicEndpoint = "127.0.0.1:9000" }),
		"missing region":          validConfigWith(func(cfg *Config) { cfg.Region = "" }),
		"missing bucket":          validConfigWith(func(cfg *Config) { cfg.Bucket = "" }),
		"missing access key":      validConfigWith(func(cfg *Config) { cfg.AccessKey = "" }),
		"missing secret key":      validConfigWith(func(cfg *Config) { cfg.SecretKey = "" }),
		"missing ttl":             validConfigWith(func(cfg *Config) { cfg.PresignTTL = 0 }),
	}

	for name, cfg := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := NewPresigner(cfg); err == nil {
				t.Fatal("NewPresigner() error = nil, want error")
			}
		})
	}
}

func TestPlaybackURLRejectsEmptyObjectKey(t *testing.T) {
	presigner, err := NewPresigner(validStorageConfig())
	if err != nil {
		t.Fatalf("NewPresigner() error = %v", err)
	}

	if _, err := presigner.PlaybackURL(context.Background(), " "); err == nil {
		t.Fatal("PlaybackURL() error = nil, want error")
	}
}

func TestPlaybackURLUsesPublicEndpointForSignedURL(t *testing.T) {
	presigner, err := NewPresigner(validStorageConfig())
	if err != nil {
		t.Fatalf("NewPresigner() error = %v", err)
	}

	rawURL, err := presigner.PlaybackURL(context.Background(), "recordings/workspace/call.mp4")
	if err != nil {
		t.Fatalf("PlaybackURL() error = %v", err)
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	if parsed.Scheme != "http" {
		t.Fatalf("Scheme = %q, want http", parsed.Scheme)
	}
	if parsed.Host != "127.0.0.1:9000" {
		t.Fatalf("Host = %q, want 127.0.0.1:9000", parsed.Host)
	}
	if strings.Contains(rawURL, "minio:9000") {
		t.Fatalf("PlaybackURL() = %q, must not expose internal endpoint", rawURL)
	}
	if parsed.Query().Get("X-Amz-Credential") == "" {
		t.Fatal("X-Amz-Credential is empty")
	}
	if parsed.Path != "/panda-recordings/recordings/workspace/call.mp4" {
		t.Fatalf("Path = %q, want bucket/object path", parsed.Path)
	}
	if parsed.Query().Get("X-Amz-Signature") == "" {
		t.Fatal("X-Amz-Signature is empty")
	}
}

func validStorageConfig() Config {
	return Config{
		Endpoint:       "http://minio:9000",
		PublicEndpoint: "http://127.0.0.1:9000",
		Region:         "us-east-1",
		Bucket:         "panda-recordings",
		AccessKey:      "pandaadmin",
		SecretKey:      "PandaMeet123!",
		ForcePathStyle: true,
		PresignTTL:     15 * time.Minute,
	}
}

func validConfigWith(mutator func(*Config)) Config {
	cfg := validStorageConfig()
	mutator(&cfg)
	return cfg
}
