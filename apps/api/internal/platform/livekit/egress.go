package livekit

import (
	"context"
	"errors"
	"fmt"
	"strings"

	platformstorage "github.com/binhhieutu/panda-meet/apps/api/internal/platform/storage"
	livekitproto "github.com/livekit/protocol/livekit"
)

// EgressStartInput describes a room recording export to S3-compatible storage.
type EgressStartInput struct {
	RoomName  string
	ObjectKey string
	Storage   platformstorage.Config
}

// EgressStartResult identifies the LiveKit egress job that was started.
type EgressStartResult struct {
	EgressID string
}

type egressAPI interface {
	StartRoomCompositeEgress(context.Context, *livekitproto.RoomCompositeEgressRequest) (*livekitproto.EgressInfo, error)
	StopEgress(context.Context, *livekitproto.StopEgressRequest) (*livekitproto.EgressInfo, error)
}

// EgressClient starts and stops LiveKit room recording egress jobs.
type EgressClient struct {
	api egressAPI
}

// NewEgressClient creates a LiveKit Egress client with LiveKit server auth.
func NewEgressClient(serverURL string, apiKey string, apiSecret string) (*EgressClient, error) {
	serverURL = strings.TrimSpace(serverURL)
	apiKey = strings.TrimSpace(apiKey)
	apiSecret = strings.TrimSpace(apiSecret)
	if serverURL == "" {
		return nil, errors.New("livekit server url must not be empty")
	}
	if err := validateURL(serverURL); err != nil {
		return nil, err
	}
	if apiKey == "" {
		return nil, errors.New("livekit api key must not be empty")
	}
	if apiSecret == "" {
		return nil, errors.New("livekit api secret must not be empty")
	}
	return &EgressClient{api: newLiveKitEgressAPI(serverURL, apiKey, apiSecret)}, nil
}

// StartRoomCompositeRecording starts an MP4 room-composite recording egress.
func (c *EgressClient) StartRoomCompositeRecording(
	ctx context.Context,
	input EgressStartInput,
) (EgressStartResult, error) {
	roomName := strings.TrimSpace(input.RoomName)
	objectKey := strings.TrimSpace(input.ObjectKey)
	if roomName == "" {
		return EgressStartResult{}, errors.New("room name must not be empty")
	}
	if objectKey == "" {
		return EgressStartResult{}, errors.New("recording object key must not be empty")
	}
	if err := input.Storage.Validate(); err != nil {
		return EgressStartResult{}, err
	}
	if c == nil || c.api == nil {
		return EgressStartResult{}, errors.New("livekit egress client must not be nil")
	}

	info, err := c.api.StartRoomCompositeEgress(ctx, buildRoomCompositeRequest(roomName, objectKey, input.Storage))
	if err != nil {
		return EgressStartResult{}, fmt.Errorf("start livekit room composite egress: %w", err)
	}
	egressID := strings.TrimSpace(info.GetEgressId())
	if egressID == "" {
		return EgressStartResult{}, errors.New("livekit egress id must not be empty")
	}
	return EgressStartResult{EgressID: egressID}, nil
}

// StopRecording stops a LiveKit egress job by ID.
func (c *EgressClient) StopRecording(ctx context.Context, egressID string) error {
	egressID = strings.TrimSpace(egressID)
	if egressID == "" {
		return errors.New("livekit egress id must not be empty")
	}
	if c == nil || c.api == nil {
		return errors.New("livekit egress client must not be nil")
	}
	if _, err := c.api.StopEgress(ctx, &livekitproto.StopEgressRequest{EgressId: egressID}); err != nil {
		return fmt.Errorf("stop livekit egress: %w", err)
	}
	return nil
}

func buildRoomCompositeRequest(roomName string, objectKey string, storage platformstorage.Config) *livekitproto.RoomCompositeEgressRequest {
	storage = trimEgressStorage(storage)
	return &livekitproto.RoomCompositeEgressRequest{
		RoomName: roomName,
		Layout:   "grid",
		FileOutputs: []*livekitproto.EncodedFileOutput{
			{
				FileType: livekitproto.EncodedFileType_MP4,
				Filepath: objectKey,
				Output: &livekitproto.EncodedFileOutput_S3{
					S3: &livekitproto.S3Upload{
						AccessKey:      storage.AccessKey,
						Secret:         storage.SecretKey,
						Region:         storage.Region,
						Endpoint:       storage.Endpoint,
						Bucket:         storage.Bucket,
						ForcePathStyle: storage.ForcePathStyle,
					},
				},
			},
		},
	}
}

func trimEgressStorage(storage platformstorage.Config) platformstorage.Config {
	storage.Endpoint = strings.TrimSpace(storage.Endpoint)
	storage.Region = strings.TrimSpace(storage.Region)
	storage.Bucket = strings.TrimSpace(storage.Bucket)
	storage.AccessKey = strings.TrimSpace(storage.AccessKey)
	storage.SecretKey = strings.TrimSpace(storage.SecretKey)
	return storage
}
