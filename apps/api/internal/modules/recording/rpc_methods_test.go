package recording

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/google/uuid"
)

func TestRPCStartRecordingUsesBearerIdentityAndMapsResponse(t *testing.T) {
	workspaceID := uuid.New()
	userID := uuid.New()
	callID := uuid.New()
	domainRecording := rpcRecording(workspaceID, callID, userID, RecordingStatusActive)
	tokenMaker := testRecordingTokenMaker(t)
	token := issueRecordingAccessToken(t, tokenMaker, userID, workspaceID)
	service := &fakeRecordingService{recording: domainRecording}
	client := newRecordingRPCClient(t, service, tokenMaker)

	resp, err := client.StartRecording(context.Background(), withRecordingBearer(connect.NewRequest(&meetv1.StartRecordingRequest{
		CallSessionId: callID.String(),
	}), token))
	if err != nil {
		t.Fatalf("StartRecording() error = %v", err)
	}
	if service.workspaceID != workspaceID || service.userID != userID || service.callID != callID {
		t.Fatalf("service input = (%s, %s, %s), want claims and call id", service.workspaceID, service.userID, service.callID)
	}
	assertRPCRecording(t, resp.Msg.GetRecording(), domainRecording)
}

func TestRPCStopRecordingUsesBearerIdentityAndMapsCompletedResponse(t *testing.T) {
	workspaceID := uuid.New()
	userID := uuid.New()
	callID := uuid.New()
	domainRecording := rpcRecording(workspaceID, callID, userID, RecordingStatusCompleted)
	duration := int64(720)
	domainRecording.EndedAt = &testRPCRecordingEndedAt
	domainRecording.DurationSeconds = &duration
	tokenMaker := testRecordingTokenMaker(t)
	token := issueRecordingAccessToken(t, tokenMaker, userID, workspaceID)
	service := &fakeRecordingService{recording: domainRecording}
	client := newRecordingRPCClient(t, service, tokenMaker)

	resp, err := client.StopRecording(context.Background(), withRecordingBearer(connect.NewRequest(&meetv1.StopRecordingRequest{
		RecordingId: domainRecording.ID.String(),
	}), token))
	if err != nil {
		t.Fatalf("StopRecording() error = %v", err)
	}
	if service.workspaceID != workspaceID || service.userID != userID || service.recordingID != domainRecording.ID {
		t.Fatalf("service input = (%s, %s, %s), want claims and recording id", service.workspaceID, service.userID, service.recordingID)
	}
	assertRPCRecording(t, resp.Msg.GetRecording(), domainRecording)
}

func TestRPCListRecordingsUsesBearerIdentityAndMapsNilOptionalFields(t *testing.T) {
	workspaceID := uuid.New()
	userID := uuid.New()
	callID := uuid.New()
	domainRecording := rpcRecording(workspaceID, callID, userID, RecordingStatusStarting)
	domainRecording.EgressID = nil
	domainRecording.ObjectKey = nil
	tokenMaker := testRecordingTokenMaker(t)
	token := issueRecordingAccessToken(t, tokenMaker, userID, workspaceID)
	service := &fakeRecordingService{recordings: []Recording{domainRecording}}
	client := newRecordingRPCClient(t, service, tokenMaker)

	resp, err := client.ListRecordings(context.Background(), withRecordingBearer(connect.NewRequest(&meetv1.ListRecordingsRequest{
		CallSessionId: callID.String(),
	}), token))
	if err != nil {
		t.Fatalf("ListRecordings() error = %v", err)
	}
	if service.workspaceID != workspaceID || service.userID != userID || service.callID != callID {
		t.Fatalf("service input = (%s, %s, %s), want claims and call id", service.workspaceID, service.userID, service.callID)
	}
	if len(resp.Msg.GetRecordings()) != 1 {
		t.Fatalf("ListRecordings() count = %d, want 1", len(resp.Msg.GetRecordings()))
	}
	assertRPCRecording(t, resp.Msg.GetRecordings()[0], domainRecording)
}

func TestRPCGetRecordingPlaybackURLUsesBearerIdentityAndMapsURL(t *testing.T) {
	workspaceID := uuid.New()
	userID := uuid.New()
	recordingID := uuid.New()
	tokenMaker := testRecordingTokenMaker(t)
	token := issueRecordingAccessToken(t, tokenMaker, userID, workspaceID)
	service := &fakeRecordingService{url: "https://storage.panda.test/playback.mp4"}
	client := newRecordingRPCClient(t, service, tokenMaker)

	resp, err := client.GetRecordingPlaybackUrl(context.Background(), withRecordingBearer(connect.NewRequest(&meetv1.GetRecordingPlaybackUrlRequest{
		RecordingId: recordingID.String(),
	}), token))
	if err != nil {
		t.Fatalf("GetRecordingPlaybackUrl() error = %v", err)
	}
	if service.workspaceID != workspaceID || service.userID != userID || service.recordingID != recordingID {
		t.Fatalf("service input = (%s, %s, %s), want claims and recording id", service.workspaceID, service.userID, service.recordingID)
	}
	if resp.Msg.GetUrl() != service.url {
		t.Fatalf("playback url = %q, want %q", resp.Msg.GetUrl(), service.url)
	}
}
