package room

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

type fakeRoomService struct {
	workspaceID uuid.UUID
	userID      uuid.UUID
	roomID      uuid.UUID
	peerID      uuid.UUID
	groupInput  CreateGroupRoomInput
	rooms       []Room
	room        Room
	err         error
	calls       int
}

func (s *fakeRoomService) ListRooms(_ context.Context, workspaceID, userID uuid.UUID) ([]Room, error) {
	s.calls++
	s.workspaceID = workspaceID
	s.userID = userID
	if s.err != nil {
		return nil, s.err
	}
	return s.rooms, nil
}

func (s *fakeRoomService) GetRoom(_ context.Context, workspaceID, roomID, userID uuid.UUID) (Room, error) {
	s.calls++
	s.workspaceID = workspaceID
	s.roomID = roomID
	s.userID = userID
	return s.room, s.err
}

func (s *fakeRoomService) CreateDirectRoom(_ context.Context, workspaceID, userID, peerID uuid.UUID) (Room, error) {
	s.calls++
	s.workspaceID = workspaceID
	s.userID = userID
	s.peerID = peerID
	return s.room, s.err
}

func (s *fakeRoomService) CreateGroupRoom(_ context.Context, input CreateGroupRoomInput) (Room, error) {
	s.calls++
	s.groupInput = input
	return s.room, s.err
}

func newRoomRPCClient(t *testing.T, service roomService, tokenMaker *platformauth.TokenMaker) meetv1connect.RoomServiceClient {
	t.Helper()
	path, handler, err := NewRPCHandler(service, tokenMaker)
	if err != nil {
		t.Fatalf("NewRPCHandler() error = %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return meetv1connect.NewRoomServiceClient(server.Client(), server.URL)
}

func testRoomTokenMaker(t *testing.T) *platformauth.TokenMaker {
	t.Helper()
	maker, err := platformauth.NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	return maker
}

func issueRoomAccessToken(t *testing.T, maker *platformauth.TokenMaker, userID, workspaceID uuid.UUID) string {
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

func withBearer[T any](req *connect.Request[T], token string) *connect.Request[T] {
	if token != "" {
		req.Header().Set("Authorization", "Bearer "+token)
	}
	return req
}

func assertRoomRPCCode(t *testing.T, err error, want connect.Code, call string) {
	t.Helper()
	if connect.CodeOf(err) != want {
		t.Fatalf("%s code = %s, want %s (err %v)", call, connect.CodeOf(err), want, err)
	}
}
