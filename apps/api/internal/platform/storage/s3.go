package storage

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Presigner generates temporary playback URLs for objects in S3-compatible storage.
type Presigner struct {
	config         Config
	client         *s3.PresignClient
	publicEndpoint *url.URL
}

// NewPresigner validates storage settings and creates an S3 presigner.
func NewPresigner(config Config) (*Presigner, error) {
	config = trimConfig(config)
	if err := config.Validate(); err != nil {
		return nil, err
	}

	publicEndpoint, err := url.Parse(config.PublicEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse storage public endpoint: %w", err)
	}

	awsConfig := aws.Config{
		Region:      config.Region,
		Credentials: credentials.NewStaticCredentialsProvider(config.AccessKey, config.SecretKey, ""),
	}
	s3Client := s3.NewFromConfig(awsConfig, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(config.Endpoint)
		options.UsePathStyle = config.ForcePathStyle
	})

	return &Presigner{
		config:         config,
		client:         s3.NewPresignClient(s3Client),
		publicEndpoint: publicEndpoint,
	}, nil
}

// PlaybackURL returns a presigned GET URL with the public endpoint host.
func (p *Presigner) PlaybackURL(ctx context.Context, objectKey string) (string, error) {
	objectKey = strings.TrimSpace(objectKey)
	if objectKey == "" {
		return "", errors.New("storage object key must not be empty")
	}

	request, err := p.client.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(p.config.Bucket),
		Key:    aws.String(objectKey),
	}, s3.WithPresignExpires(p.config.PresignTTL))
	if err != nil {
		return "", fmt.Errorf("presign storage object: %w", err)
	}

	signedURL, err := url.Parse(request.URL)
	if err != nil {
		return "", fmt.Errorf("parse presigned storage url: %w", err)
	}
	signedURL.Scheme = p.publicEndpoint.Scheme
	signedURL.Host = p.publicEndpoint.Host
	return signedURL.String(), nil
}

func trimConfig(config Config) Config {
	config.Endpoint = strings.TrimSpace(config.Endpoint)
	config.PublicEndpoint = strings.TrimSpace(config.PublicEndpoint)
	config.Region = strings.TrimSpace(config.Region)
	config.Bucket = strings.TrimSpace(config.Bucket)
	config.AccessKey = strings.TrimSpace(config.AccessKey)
	config.SecretKey = strings.TrimSpace(config.SecretKey)
	return config
}
