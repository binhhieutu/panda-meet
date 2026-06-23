package app

import (
	"fmt"
	"net/http"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
	callmodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/call"
	recordingmodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/recording"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/livekit"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/storage"
)

type recordingRPCHandlerFactory func(*recordingmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)

func newRecordingRuntime(
	cfg config.Config,
	authClient authEntClient,
	tokenMaker *platformauth.TokenMaker,
	handlerFactory recordingRPCHandlerFactory,
) (string, http.Handler, error) {
	if handlerFactory == nil {
		handlerFactory = newRecordingRPCHandler
	}
	service, err := newRecordingService(cfg, authClient)
	if err != nil {
		return "", nil, fmt.Errorf("create recording service: %w", err)
	}
	path, handler, err := handlerFactory(service, tokenMaker)
	if err != nil {
		return "", nil, fmt.Errorf("create recording rpc handler: %w", err)
	}
	return path, handler, nil
}

func newRecordingService(cfg config.Config, authClient authEntClient) (*recordingmodule.Service, error) {
	storageConfig := recordingStorageConfig(cfg)
	egressClient, err := livekit.NewEgressClient(cfg.LiveKitServerURL, cfg.LiveKitAPIKey, cfg.LiveKitAPISecret)
	if err != nil {
		return nil, err
	}
	presigner, err := storage.NewPresigner(storageConfig)
	if err != nil {
		return nil, err
	}
	return recordingmodule.NewService(recordingmodule.ServiceConfig{
		Repository: recordingmodule.NewEntRepository(authClient),
		Calls:      callmodule.NewEntRepository(authClient),
		Egress:     egressClient,
		Signer:     presigner,
		Storage:    storageConfig,
	})
}

func recordingStorageConfig(cfg config.Config) storage.Config {
	return storage.Config{
		Endpoint:       cfg.S3Endpoint,
		PublicEndpoint: cfg.S3PublicEndpoint,
		Region:         cfg.S3Region,
		Bucket:         cfg.S3Bucket,
		AccessKey:      cfg.S3AccessKey,
		SecretKey:      cfg.S3SecretKey,
		ForcePathStyle: cfg.S3ForcePathStyle,
		PresignTTL:     time.Duration(cfg.S3PresignTTLSeconds) * time.Second,
	}
}

func newRecordingRPCHandler(service *recordingmodule.Service, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	return recordingmodule.NewRPCHandler(service, tokenMaker)
}
