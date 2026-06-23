package storage

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Config contains S3-compatible storage settings for recording playback URLs.
type Config struct {
	Endpoint       string
	PublicEndpoint string
	Region         string
	Bucket         string
	AccessKey      string
	SecretKey      string
	ForcePathStyle bool
	PresignTTL     time.Duration
}

// Validate checks that S3-compatible storage settings are usable.
func (c Config) Validate() error {
	if err := validateHTTPURL("storage endpoint", c.Endpoint); err != nil {
		return err
	}
	if err := validateHTTPURL("storage public endpoint", c.PublicEndpoint); err != nil {
		return err
	}
	if strings.TrimSpace(c.Region) == "" {
		return errors.New("storage region must not be empty")
	}
	if strings.TrimSpace(c.Bucket) == "" {
		return errors.New("storage bucket must not be empty")
	}
	if strings.TrimSpace(c.AccessKey) == "" {
		return errors.New("storage access key must not be empty")
	}
	if strings.TrimSpace(c.SecretKey) == "" {
		return errors.New("storage secret key must not be empty")
	}
	if c.PresignTTL <= 0 {
		return errors.New("storage presign ttl must be positive")
	}
	return nil
}

func validateHTTPURL(name string, raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("%s must be valid: %w", name, err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("%s scheme must be http or https", name)
	}
	if parsed.Host == "" {
		return fmt.Errorf("%s host must not be empty", name)
	}
	return nil
}
