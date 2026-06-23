package call

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/google/uuid"
)

func TestRPCStartDirectCallUsesBearerIdentityAndMapsResponse(t *testing.T) {
	workspaceID := uuid.New()
	callerID := uuid.New()
	peerID := uuid.New()
	domainCall, join := activeCall(workspaceID, callerID, CallTypeDirect)
	tokenMaker := testCallTokenMaker(t)
	token := issueCallAccessToken(t, tokenMaker, callerID, workspaceID)
	service := &fakeCallService{call: domainCall, join: join}
	client := newCallRPCClient(t, service, tokenMaker)

	resp, err := client.StartDirectCall(context.Background(), withCallBearer(connect.NewRequest(&meetv1.StartDirectCallRequest{
		PeerUserId: peerID.String(),
	}), token))
	if err != nil {
		t.Fatalf("StartDirectCall() error = %v", err)
	}
	if service.workspaceID != workspaceID || service.userID != callerID || service.peerID != peerID {
		t.Fatalf("service input = (%s, %s, %s), want claims and peer id", service.workspaceID, service.userID, service.peerID)
	}
	assertRPCCallSession(t, resp.Msg.GetCall(), domainCall)
	assertRPCLiveKitJoin(t, resp.Msg.GetLivekit(), join)
}

func TestRPCStartGroupCallUsesBearerIdentityAndRoomID(t *testing.T) {
	workspaceID := uuid.New()
	callerID := uuid.New()
	roomID := uuid.New()
	domainCall, join := activeCall(workspaceID, callerID, CallTypeGroup)
	domainCall.RoomID = roomID
	tokenMaker := testCallTokenMaker(t)
	token := issueCallAccessToken(t, tokenMaker, callerID, workspaceID)
	service := &fakeCallService{call: domainCall, join: join}
	client := newCallRPCClient(t, service, tokenMaker)

	resp, err := client.StartGroupCall(context.Background(), withCallBearer(connect.NewRequest(&meetv1.StartGroupCallRequest{
		RoomId: roomID.String(),
	}), token))
	if err != nil {
		t.Fatalf("StartGroupCall() error = %v", err)
	}
	if service.workspaceID != workspaceID || service.userID != callerID || service.roomID != roomID {
		t.Fatalf("service input = (%s, %s, %s), want claims and room id", service.workspaceID, service.userID, service.roomID)
	}
	assertRPCCallSession(t, resp.Msg.GetCall(), domainCall)
	assertRPCLiveKitJoin(t, resp.Msg.GetLivekit(), join)
}

func TestRPCJoinCallUsesBearerIdentityAndCallSessionID(t *testing.T) {
	workspaceID := uuid.New()
	callerID := uuid.New()
	domainCall, join := activeCall(workspaceID, callerID, CallTypeGroup)
	tokenMaker := testCallTokenMaker(t)
	token := issueCallAccessToken(t, tokenMaker, callerID, workspaceID)
	service := &fakeCallService{call: domainCall, join: join}
	client := newCallRPCClient(t, service, tokenMaker)

	resp, err := client.JoinCall(context.Background(), withCallBearer(connect.NewRequest(&meetv1.JoinCallRequest{
		CallSessionId: domainCall.ID.String(),
	}), token))
	if err != nil {
		t.Fatalf("JoinCall() error = %v", err)
	}
	if service.workspaceID != workspaceID || service.userID != callerID || service.callID != domainCall.ID {
		t.Fatalf("service input = (%s, %s, %s), want claims and call id", service.workspaceID, service.userID, service.callID)
	}
	assertRPCCallSession(t, resp.Msg.GetCall(), domainCall)
	assertRPCLiveKitJoin(t, resp.Msg.GetLivekit(), join)
}

func TestRPCEndCallMapsEndedCallResponse(t *testing.T) {
	workspaceID := uuid.New()
	callerID := uuid.New()
	domainCall, _ := activeCall(workspaceID, callerID, CallTypeGroup)
	domainCall.Status = CallStatusEnded
	domainCall.EndedAt = &testRPCEndedAt
	tokenMaker := testCallTokenMaker(t)
	token := issueCallAccessToken(t, tokenMaker, callerID, workspaceID)
	service := &fakeCallService{call: domainCall}
	client := newCallRPCClient(t, service, tokenMaker)

	resp, err := client.EndCall(context.Background(), withCallBearer(connect.NewRequest(&meetv1.EndCallRequest{
		CallSessionId: domainCall.ID.String(),
	}), token))
	if err != nil {
		t.Fatalf("EndCall() error = %v", err)
	}
	if service.workspaceID != workspaceID || service.userID != callerID || service.callID != domainCall.ID {
		t.Fatalf("service input = (%s, %s, %s), want claims and call id", service.workspaceID, service.userID, service.callID)
	}
	assertRPCCallSession(t, resp.Msg.GetCall(), domainCall)
}

func activeCall(workspaceID, starterID uuid.UUID, callType string) (CallSession, LiveKitJoin) {
	callID := uuid.New()
	call := CallSession{
		ID:              callID,
		WorkspaceID:     workspaceID,
		RoomID:          uuid.New(),
		LiveKitRoomName: "panda-room",
		Type:            callType,
		Status:          CallStatusActive,
		StartedBy:       starterID,
		StartedAt:       testRPCStartedAt,
	}
	join := LiveKitJoin{
		RoomName:            call.LiveKitRoomName,
		ParticipantIdentity: workspaceID.String() + ":" + starterID.String(),
		Token:               "livekit-token",
		URL:                 "wss://livekit.panda.test",
	}
	return call, join
}

func assertRPCLiveKitJoin(t *testing.T, got *meetv1.LiveKitJoin, want LiveKitJoin) {
	t.Helper()
	if got.GetRoomName() != want.RoomName || got.GetParticipantIdentity() != want.ParticipantIdentity ||
		got.GetToken() != want.Token || got.GetUrl() != want.URL {
		t.Fatalf("livekit join = %#v, want mapped domain join", got)
	}
}
