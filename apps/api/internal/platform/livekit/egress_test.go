package livekit

import (
	"context"
	"errors"
	"strings"
	"testing"

	platformstorage "github.com/binhhieutu/panda-meet/apps/api/internal/platform/storage"
	livekitproto "github.com/livekit/protocol/livekit"
	"github.com/twitchtv/twirp"
)

func TestStartRoomCompositeRecordingBuildsRequest(t *testing.T) {
	fake := &fakeEgressAPI{egressID: "egress-123"}
	client := &EgressClient{api: fake}

	result, err := client.StartRoomCompositeRecording(context.Background(), EgressStartInput{
		RoomName:  "standup-room",
		ObjectKey: "recordings/workspace/call.mp4",
		Storage:   validEgressStorageConfig(),
	})
	if err != nil {
		t.Fatalf("StartRoomCompositeRecording() error = %v", err)
	}
	if result.EgressID != "egress-123" {
		t.Fatalf("EgressID = %q, want egress-123", result.EgressID)
	}

	req := fake.startRequest
	if req == nil {
		t.Fatal("start request is nil")
	}
	if req.GetRoomName() != "standup-room" {
		t.Fatalf("RoomName = %q, want standup-room", req.GetRoomName())
	}
	if req.GetLayout() != "grid" {
		t.Fatalf("Layout = %q, want grid", req.GetLayout())
	}
	if len(req.GetFileOutputs()) != 1 {
		t.Fatalf("FileOutputs len = %d, want 1", len(req.GetFileOutputs()))
	}
	output := req.GetFileOutputs()[0]
	if output.GetFileType() != livekitproto.EncodedFileType_MP4 {
		t.Fatalf("FileType = %v, want MP4", output.GetFileType())
	}
	if output.GetFilepath() != "recordings/workspace/call.mp4" {
		t.Fatalf("Filepath = %q, want object key", output.GetFilepath())
	}

	s3 := output.GetS3()
	if s3 == nil {
		t.Fatal("S3 output is nil")
	}
	if s3.GetBucket() != "panda-recordings" {
		t.Fatalf("Bucket = %q, want panda-recordings", s3.GetBucket())
	}
	if s3.GetEndpoint() != "http://minio:9000" {
		t.Fatalf("Endpoint = %q, want internal MinIO endpoint", s3.GetEndpoint())
	}
	if s3.GetRegion() != "us-east-1" {
		t.Fatalf("Region = %q, want us-east-1", s3.GetRegion())
	}
	if s3.GetAccessKey() != "pandaadmin" {
		t.Fatalf("AccessKey = %q, want pandaadmin", s3.GetAccessKey())
	}
	if s3.GetSecret() != "PandaMeet123!" {
		t.Fatalf("Secret = %q, want configured secret", s3.GetSecret())
	}
	if !s3.GetForcePathStyle() {
		t.Fatal("ForcePathStyle = false, want true")
	}
}

func TestStartRoomCompositeRecordingRejectsMissingInput(t *testing.T) {
	client := &EgressClient{api: &fakeEgressAPI{}}
	tests := map[string]EgressStartInput{
		"missing room":   {ObjectKey: "recordings/call.mp4", Storage: validEgressStorageConfig()},
		"missing object": {RoomName: "standup-room", Storage: validEgressStorageConfig()},
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := client.StartRoomCompositeRecording(context.Background(), input); err == nil {
				t.Fatal("StartRoomCompositeRecording() error = nil, want error")
			}
		})
	}
}

func TestStopRecordingRejectsMissingEgressID(t *testing.T) {
	client := &EgressClient{api: &fakeEgressAPI{}}

	if err := client.StopRecording(context.Background(), " "); err == nil {
		t.Fatal("StopRecording() error = nil, want error")
	}
}

func TestStopRecordingCallsEgressClient(t *testing.T) {
	fake := &fakeEgressAPI{}
	client := &EgressClient{api: fake}

	if err := client.StopRecording(context.Background(), "egress-123"); err != nil {
		t.Fatalf("StopRecording() error = %v", err)
	}
	if fake.stopID != "egress-123" {
		t.Fatalf("stopID = %q, want egress-123", fake.stopID)
	}
}

func TestLiveKitEgressAPIAddsRecordAuthorizationHeader(t *testing.T) {
	api := &liveKitEgressAPI{
		apiKey:    "devkey",
		apiSecret: "devsecretdevsecretdevsecret12",
	}

	ctx, err := api.withRecordAuth(context.Background())
	if err != nil {
		t.Fatalf("withRecordAuth() error = %v", err)
	}
	headers, ok := twirp.HTTPRequestHeaders(ctx)
	if !ok {
		t.Fatal("HTTPRequestHeaders missing from context")
	}
	authHeader := headers.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		t.Fatalf("Authorization = %q, want bearer token", authHeader)
	}
}

func TestLiveKitHTTPURLConvertsWebSocketSchemes(t *testing.T) {
	tests := map[string]string{
		"ws://livekit:7880":            "http://livekit:7880",
		"wss://livekit.example.test":   "https://livekit.example.test",
		"http://livekit.internal:7880": "http://livekit.internal:7880",
	}

	for input, want := range tests {
		t.Run(input, func(t *testing.T) {
			if got := liveKitHTTPURL(input); got != want {
				t.Fatalf("liveKitHTTPURL(%q) = %q, want %q", input, got, want)
			}
		})
	}
}

type fakeEgressAPI struct {
	startRequest *livekitproto.RoomCompositeEgressRequest
	stopID       string
	egressID     string
	err          error
}

func (f *fakeEgressAPI) StartRoomCompositeEgress(
	_ context.Context,
	req *livekitproto.RoomCompositeEgressRequest,
) (*livekitproto.EgressInfo, error) {
	f.startRequest = req
	if f.err != nil {
		return nil, f.err
	}
	if f.egressID == "" {
		return nil, errors.New("missing fake egress id")
	}
	return &livekitproto.EgressInfo{EgressId: f.egressID}, nil
}

func (f *fakeEgressAPI) StopEgress(
	_ context.Context,
	req *livekitproto.StopEgressRequest,
) (*livekitproto.EgressInfo, error) {
	f.stopID = req.GetEgressId()
	if f.err != nil {
		return nil, f.err
	}
	return &livekitproto.EgressInfo{EgressId: req.GetEgressId()}, nil
}

func validEgressStorageConfig() platformstorage.Config {
	return platformstorage.Config{
		Endpoint:       "http://minio:9000",
		PublicEndpoint: "http://127.0.0.1:9000",
		Region:         "us-east-1",
		Bucket:         "panda-recordings",
		AccessKey:      "pandaadmin",
		SecretKey:      "PandaMeet123!",
		ForcePathStyle: true,
		PresignTTL:     900000000000,
	}
}
