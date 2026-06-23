package recording

import (
	"context"
	"errors"
	"strings"
	"testing"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

func TestNewRPCHandlerRejectsMissingDependencies(t *testing.T) {
	var typedNil *fakeRecordingService
	cases := []struct {
		name       string
		service    recordingService
		tokenMaker *platformauth.TokenMaker
	}{
		{name: "nil service", tokenMaker: testRecordingTokenMaker(t)},
		{name: "typed nil service", service: typedNil, tokenMaker: testRecordingTokenMaker(t)},
		{name: "nil token maker", service: &fakeRecordingService{}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := NewRPCHandler(tt.service, tt.tokenMaker); err == nil {
				t.Fatal("NewRPCHandler() error = nil, want error")
			}
		})
	}
}

func TestRPCMissingBearerReturnsUnauthenticatedWithoutServiceCall(t *testing.T) {
	service := &fakeRecordingService{}
	client := newRecordingRPCClient(t, service, testRecordingTokenMaker(t))

	_, err := client.ListRecordings(context.Background(), connect.NewRequest(&meetv1.ListRecordingsRequest{
		CallSessionId: uuid.NewString(),
	}))
	assertRecordingRPCCode(t, err, connect.CodeUnauthenticated, "ListRecordings()")
	if service.calls != 0 {
		t.Fatalf("service calls = %d, want 0", service.calls)
	}
}

func TestRPCRejectsInvalidUUIDWithoutServiceCall(t *testing.T) {
	tokenMaker := testRecordingTokenMaker(t)
	token := issueRecordingAccessToken(t, tokenMaker, uuid.New(), uuid.New())

	tests := []struct {
		name string
		call func(client recordingRPCClient) error
	}{
		{name: "start", call: func(client recordingRPCClient) error {
			_, err := client.StartRecording(context.Background(), withRecordingBearer(connect.NewRequest(&meetv1.StartRecordingRequest{
				CallSessionId: "not-a-uuid",
			}), token))
			return err
		}},
		{name: "stop", call: func(client recordingRPCClient) error {
			_, err := client.StopRecording(context.Background(), withRecordingBearer(connect.NewRequest(&meetv1.StopRecordingRequest{
				RecordingId: "not-a-uuid",
			}), token))
			return err
		}},
		{name: "list", call: func(client recordingRPCClient) error {
			_, err := client.ListRecordings(context.Background(), withRecordingBearer(connect.NewRequest(&meetv1.ListRecordingsRequest{
				CallSessionId: "not-a-uuid",
			}), token))
			return err
		}},
		{name: "playback", call: func(client recordingRPCClient) error {
			_, err := client.GetRecordingPlaybackUrl(context.Background(), withRecordingBearer(connect.NewRequest(&meetv1.GetRecordingPlaybackUrlRequest{
				RecordingId: "not-a-uuid",
			}), token))
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeRecordingService{}
			client := newRecordingRPCClient(t, service, tokenMaker)

			err := tt.call(client)
			assertRecordingRPCCode(t, err, connect.CodeInvalidArgument, tt.name)
			if service.calls != 0 {
				t.Fatalf("service calls = %d, want 0", service.calls)
			}
		})
	}
}

func TestRPCMapsRecordingServiceDomainErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code connect.Code
	}{
		{name: "recording not found", err: ErrRecordingNotFound, code: connect.CodeNotFound},
		{name: "call not found", err: ErrCallNotFound, code: connect.CodeNotFound},
		{name: "forbidden", err: ErrForbidden, code: connect.CodePermissionDenied},
		{name: "invalid argument", err: ErrInvalidArgument, code: connect.CodeInvalidArgument},
		{name: "call ended", err: ErrCallEnded, code: connect.CodeInvalidArgument},
		{name: "playback not ready", err: ErrPlaybackNotReady, code: connect.CodeInvalidArgument},
		{name: "recording not active", err: ErrRecordingNotActive, code: connect.CodeInvalidArgument},
		{name: "recording store failed", err: ErrRecordingStoreFailed, code: connect.CodeInternal},
		{name: "call lookup failed", err: ErrCallLookupFailed, code: connect.CodeInternal},
		{name: "recording start failed", err: ErrRecordingStartFailed, code: connect.CodeInternal},
		{name: "recording stop failed", err: ErrRecordingStopFailed, code: connect.CodeInternal},
		{name: "playback sign failed", err: ErrPlaybackSignFailed, code: connect.CodeInternal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenMaker := testRecordingTokenMaker(t)
			token := issueRecordingAccessToken(t, tokenMaker, uuid.New(), uuid.New())
			service := &fakeRecordingService{err: tt.err}
			client := newRecordingRPCClient(t, service, tokenMaker)

			_, err := client.StopRecording(context.Background(), withRecordingBearer(connect.NewRequest(&meetv1.StopRecordingRequest{
				RecordingId: uuid.NewString(),
			}), token))
			assertRecordingRPCCode(t, err, tt.code, "StopRecording()")
		})
	}
}

func TestRPCRedactsUnexpectedRecordingServiceErrors(t *testing.T) {
	tokenMaker := testRecordingTokenMaker(t)
	token := issueRecordingAccessToken(t, tokenMaker, uuid.New(), uuid.New())
	service := &fakeRecordingService{err: errors.New("provider secret leaked")}
	client := newRecordingRPCClient(t, service, tokenMaker)

	_, err := client.GetRecordingPlaybackUrl(context.Background(), withRecordingBearer(connect.NewRequest(&meetv1.GetRecordingPlaybackUrlRequest{
		RecordingId: uuid.NewString(),
	}), token))
	assertRecordingRPCCode(t, err, connect.CodeInternal, "GetRecordingPlaybackUrl()")
	if strings.Contains(err.Error(), "provider secret leaked") {
		t.Fatalf("GetRecordingPlaybackUrl() error = %q, want redacted internal error", err.Error())
	}
}
