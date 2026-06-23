package recording

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

var (
	testRPCRecordingStartedAt = time.Date(2026, 6, 23, 8, 0, 0, 0, time.UTC)
	testRPCRecordingEndedAt   = time.Date(2026, 6, 23, 8, 12, 0, 0, time.UTC)
)

type recordingRPCClient = meetv1connect.RecordingServiceClient

type fakeRecordingService struct {
	workspaceID uuid.UUID
	userID      uuid.UUID
	callID      uuid.UUID
	recordingID uuid.UUID
	recording   Recording
	recordings  []Recording
	url         string
	err         error
	calls       int
}

func (s *fakeRecordingService) StartRecording(_ context.Context, workspaceID, callID, userID uuid.UUID) (Recording, error) {
	s.record(workspaceID, userID)
	s.callID = callID
	return s.recording, s.err
}

func (s *fakeRecordingService) StopRecording(_ context.Context, workspaceID, recordingID, userID uuid.UUID) (Recording, error) {
	s.record(workspaceID, userID)
	s.recordingID = recordingID
	return s.recording, s.err
}

func (s *fakeRecordingService) ListRecordings(_ context.Context, workspaceID, callID, userID uuid.UUID) ([]Recording, error) {
	s.record(workspaceID, userID)
	s.callID = callID
	return s.recordings, s.err
}

func (s *fakeRecordingService) GetRecordingPlaybackURL(_ context.Context, workspaceID, recordingID, userID uuid.UUID) (string, error) {
	s.record(workspaceID, userID)
	s.recordingID = recordingID
	return s.url, s.err
}

func (s *fakeRecordingService) record(workspaceID, userID uuid.UUID) {
	s.calls++
	s.workspaceID = workspaceID
	s.userID = userID
}

func newRecordingRPCClient(t *testing.T, service recordingService, tokenMaker *platformauth.TokenMaker) meetv1connect.RecordingServiceClient {
	t.Helper()
	path, handler, err := NewRPCHandler(service, tokenMaker)
	if err != nil {
		t.Fatalf("NewRPCHandler() error = %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return meetv1connect.NewRecordingServiceClient(server.Client(), server.URL)
}

func testRecordingTokenMaker(t *testing.T) *platformauth.TokenMaker {
	t.Helper()
	maker, err := platformauth.NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	return maker
}

func issueRecordingAccessToken(t *testing.T, maker *platformauth.TokenMaker, userID, workspaceID uuid.UUID) string {
	t.Helper()
	token, err := maker.IssueAccessToken(platformauth.TokenSubject{
		UserID:      userID.String(),
		WorkspaceID: workspaceID.String(),
		Email:       "recorder@panda.test",
	}, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}
	return token
}

func withRecordingBearer[T any](req *connect.Request[T], token string) *connect.Request[T] {
	if token != "" {
		req.Header().Set("Authorization", "Bearer "+token)
	}
	return req
}

func assertRecordingRPCCode(t *testing.T, err error, want connect.Code, call string) {
	t.Helper()
	if connect.CodeOf(err) != want {
		t.Fatalf("%s code = %s, want %s (err %v)", call, connect.CodeOf(err), want, err)
	}
}

func assertRPCRecording(t *testing.T, got *meetv1.Recording, want Recording) {
	t.Helper()
	if got.GetId() != want.ID.String() || got.GetWorkspaceId() != want.WorkspaceID.String() ||
		got.GetCallSessionId() != want.CallSessionID.String() || got.GetStartedBy() != want.StartedBy.String() ||
		!got.GetStartedAt().AsTime().Equal(want.StartedAt) {
		t.Fatalf("recording = %#v, want mapped domain recording", got)
	}
	if got.GetEgressId() != optionalString(want.EgressID) || got.GetObjectKey() != optionalString(want.ObjectKey) {
		t.Fatalf("recording optional strings = (%q, %q), want mapped domain values", got.GetEgressId(), got.GetObjectKey())
	}
	if got.GetStatus() != wantRPCRecordingStatus(want.Status) {
		t.Fatalf("recording status = %s, want mapped %q", got.GetStatus(), want.Status)
	}
	if want.EndedAt == nil && got.GetEndedAt() != nil {
		t.Fatalf("ended_at = %v, want nil", got.GetEndedAt())
	}
	if want.EndedAt != nil && !got.GetEndedAt().AsTime().Equal(*want.EndedAt) {
		t.Fatalf("ended_at = %v, want %v", got.GetEndedAt().AsTime(), *want.EndedAt)
	}
	if want.DurationSeconds == nil && got.GetDurationSeconds() != 0 {
		t.Fatalf("duration_seconds = %d, want zero", got.GetDurationSeconds())
	}
	if want.DurationSeconds != nil && got.GetDurationSeconds() != *want.DurationSeconds {
		t.Fatalf("duration_seconds = %d, want %d", got.GetDurationSeconds(), *want.DurationSeconds)
	}
}

func wantRPCRecordingStatus(value string) meetv1.RecordingStatus {
	switch value {
	case RecordingStatusStarting:
		return meetv1.RecordingStatus_RECORDING_STATUS_STARTING
	case RecordingStatusActive:
		return meetv1.RecordingStatus_RECORDING_STATUS_ACTIVE
	case RecordingStatusCompleted:
		return meetv1.RecordingStatus_RECORDING_STATUS_COMPLETED
	case RecordingStatusFailed:
		return meetv1.RecordingStatus_RECORDING_STATUS_FAILED
	default:
		return meetv1.RecordingStatus_RECORDING_STATUS_UNSPECIFIED
	}
}

func rpcRecording(workspaceID, callID, starterID uuid.UUID, status string) Recording {
	egressID := "egress-123"
	objectKey := "recordings/workspace/call/recording.mp4"
	return Recording{
		ID:            uuid.New(),
		WorkspaceID:   workspaceID,
		CallSessionID: callID,
		EgressID:      &egressID,
		Status:        status,
		ObjectKey:     &objectKey,
		StartedBy:     starterID,
		StartedAt:     testRPCRecordingStartedAt,
	}
}
