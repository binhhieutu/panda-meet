package call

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
	testRPCStartedAt = time.Date(2026, 6, 23, 7, 30, 0, 0, time.UTC)
	testRPCEndedAt   = time.Date(2026, 6, 23, 7, 45, 0, 0, time.UTC)
)

type fakeCallService struct {
	workspaceID uuid.UUID
	userID      uuid.UUID
	peerID      uuid.UUID
	roomID      uuid.UUID
	callID      uuid.UUID
	call        CallSession
	join        LiveKitJoin
	err         error
	calls       int
}

func (s *fakeCallService) StartDirectCall(_ context.Context, workspaceID, userID, peerID uuid.UUID) (CallSession, LiveKitJoin, error) {
	s.record(workspaceID, userID)
	s.peerID = peerID
	return s.call, s.join, s.err
}

func (s *fakeCallService) StartGroupCall(_ context.Context, workspaceID, roomID, userID uuid.UUID) (CallSession, LiveKitJoin, error) {
	s.record(workspaceID, userID)
	s.roomID = roomID
	return s.call, s.join, s.err
}

func (s *fakeCallService) JoinCall(_ context.Context, workspaceID, callID, userID uuid.UUID) (CallSession, LiveKitJoin, error) {
	s.record(workspaceID, userID)
	s.callID = callID
	return s.call, s.join, s.err
}

func (s *fakeCallService) EndCall(_ context.Context, workspaceID, callID, userID uuid.UUID) (CallSession, error) {
	s.record(workspaceID, userID)
	s.callID = callID
	return s.call, s.err
}

func (s *fakeCallService) record(workspaceID, userID uuid.UUID) {
	s.calls++
	s.workspaceID = workspaceID
	s.userID = userID
}

func newCallRPCClient(t *testing.T, service callService, tokenMaker *platformauth.TokenMaker) meetv1connect.CallServiceClient {
	t.Helper()
	path, handler, err := NewRPCHandler(service, tokenMaker)
	if err != nil {
		t.Fatalf("NewRPCHandler() error = %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return meetv1connect.NewCallServiceClient(server.Client(), server.URL)
}

func testCallTokenMaker(t *testing.T) *platformauth.TokenMaker {
	t.Helper()
	maker, err := platformauth.NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	return maker
}

func issueCallAccessToken(t *testing.T, maker *platformauth.TokenMaker, userID, workspaceID uuid.UUID) string {
	t.Helper()
	token, err := maker.IssueAccessToken(platformauth.TokenSubject{
		UserID:      userID.String(),
		WorkspaceID: workspaceID.String(),
		Email:       "caller@panda.test",
	}, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}
	return token
}

func withCallBearer[T any](req *connect.Request[T], token string) *connect.Request[T] {
	if token != "" {
		req.Header().Set("Authorization", "Bearer "+token)
	}
	return req
}

func assertCallRPCCode(t *testing.T, err error, want connect.Code, call string) {
	t.Helper()
	if connect.CodeOf(err) != want {
		t.Fatalf("%s code = %s, want %s (err %v)", call, connect.CodeOf(err), want, err)
	}
}

func assertRPCCallSession(t *testing.T, got *meetv1.CallSession, want CallSession) {
	t.Helper()
	if got.GetId() != want.ID.String() || got.GetWorkspaceId() != want.WorkspaceID.String() ||
		got.GetRoomId() != want.RoomID.String() || got.GetLivekitRoomName() != want.LiveKitRoomName ||
		got.GetStartedBy() != want.StartedBy.String() || !got.GetStartedAt().AsTime().Equal(want.StartedAt) {
		t.Fatalf("call session = %#v, want mapped domain call", got)
	}
	if got.GetType() != wantRPCRoomType(want.Type) || got.GetStatus() != wantRPCCallStatus(want.Status) {
		t.Fatalf("call enums = (%s, %s), want mapped domain enums", got.GetType(), got.GetStatus())
	}
	if want.EndedAt == nil && got.GetEndedAt() != nil {
		t.Fatalf("ended_at = %v, want nil", got.GetEndedAt())
	}
	if want.EndedAt != nil && !got.GetEndedAt().AsTime().Equal(*want.EndedAt) {
		t.Fatalf("ended_at = %v, want %v", got.GetEndedAt().AsTime(), *want.EndedAt)
	}
}

func wantRPCRoomType(value string) meetv1.RoomType {
	switch value {
	case CallTypeDirect:
		return meetv1.RoomType_ROOM_TYPE_DIRECT
	case CallTypeGroup:
		return meetv1.RoomType_ROOM_TYPE_GROUP
	default:
		return meetv1.RoomType_ROOM_TYPE_UNSPECIFIED
	}
}

func wantRPCCallStatus(value string) meetv1.CallStatus {
	switch value {
	case CallStatusActive:
		return meetv1.CallStatus_CALL_STATUS_ACTIVE
	case CallStatusEnded:
		return meetv1.CallStatus_CALL_STATUS_ENDED
	default:
		return meetv1.CallStatus_CALL_STATUS_UNSPECIFIED
	}
}
