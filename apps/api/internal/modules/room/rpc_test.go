package room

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
	var typedNil *fakeRoomService
	cases := []struct {
		name       string
		service    roomService
		tokenMaker *platformauth.TokenMaker
	}{
		{name: "nil service", tokenMaker: testRoomTokenMaker(t)},
		{name: "typed nil service", service: typedNil, tokenMaker: testRoomTokenMaker(t)},
		{name: "nil token maker", service: &fakeRoomService{}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := NewRPCHandler(tt.service, tt.tokenMaker); err == nil {
				t.Fatal("NewRPCHandler() error = nil, want error")
			}
		})
	}
}

func TestRPCListRoomsUsesBearerIdentityAndReturnsRooms(t *testing.T) {
	workspaceID := uuid.New()
	callerID := uuid.New()
	roomID := uuid.New()
	tokenMaker := testRoomTokenMaker(t)
	token := issueRoomAccessToken(t, tokenMaker, callerID, workspaceID)
	service := &fakeRoomService{rooms: []Room{{
		ID: roomID, WorkspaceID: workspaceID, Name: "Daily", Type: RoomTypeGroup,
		CreatedBy: callerID, CreatedAt: testCreatedAt,
	}}}
	client := newRoomRPCClient(t, service, tokenMaker)

	resp, err := client.ListRooms(context.Background(), withBearer(connect.NewRequest(&meetv1.ListRoomsRequest{}), token))
	if err != nil {
		t.Fatalf("ListRooms() error = %v", err)
	}
	if service.workspaceID != workspaceID || service.userID != callerID {
		t.Fatalf("service identity = (%s, %s), want (%s, %s)", service.workspaceID, service.userID, workspaceID, callerID)
	}
	got := resp.Msg.GetRooms()
	if len(got) != 1 || got[0].GetId() != roomID.String() || got[0].GetType() != meetv1.RoomType_ROOM_TYPE_GROUP ||
		got[0].GetCreatedAt().AsTime() != testCreatedAt {
		t.Fatalf("ListRooms() rooms = %#v, want mapped group room", got)
	}
}

func TestRPCGetRoomRejectsInvalidRoomID(t *testing.T) {
	tokenMaker := testRoomTokenMaker(t)
	token := issueRoomAccessToken(t, tokenMaker, uuid.New(), uuid.New())
	service := &fakeRoomService{}
	client := newRoomRPCClient(t, service, tokenMaker)

	_, err := client.GetRoom(context.Background(), withBearer(connect.NewRequest(&meetv1.GetRoomRequest{RoomId: "bad-room-id"}), token))
	assertRoomRPCCode(t, err, connect.CodeInvalidArgument, "GetRoom()")
	if service.calls != 0 {
		t.Fatalf("service calls = %d, want 0", service.calls)
	}
}

func TestRPCMapsRoomServiceDomainErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code connect.Code
	}{
		{name: "not found", err: ErrRoomNotFound, code: connect.CodeNotFound},
		{name: "forbidden", err: ErrForbidden, code: connect.CodePermissionDenied},
		{name: "invalid argument", err: ErrInvalidArgument, code: connect.CodeInvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenMaker := testRoomTokenMaker(t)
			token := issueRoomAccessToken(t, tokenMaker, uuid.New(), uuid.New())
			service := &fakeRoomService{err: tt.err}
			client := newRoomRPCClient(t, service, tokenMaker)

			_, err := client.GetRoom(context.Background(), withBearer(connect.NewRequest(&meetv1.GetRoomRequest{RoomId: uuid.NewString()}), token))
			assertRoomRPCCode(t, err, tt.code, "GetRoom()")
		})
	}
}

func TestRPCRedactsUnexpectedErrors(t *testing.T) {
	tokenMaker := testRoomTokenMaker(t)
	token := issueRoomAccessToken(t, tokenMaker, uuid.New(), uuid.New())
	service := &fakeRoomService{err: errors.New("database password leaked")}
	client := newRoomRPCClient(t, service, tokenMaker)

	_, err := client.ListRooms(context.Background(), withBearer(connect.NewRequest(&meetv1.ListRoomsRequest{}), token))
	assertRoomRPCCode(t, err, connect.CodeInternal, "ListRooms()")
	if strings.Contains(err.Error(), "database password leaked") {
		t.Fatalf("ListRooms() error = %q, want redacted internal error", err.Error())
	}
}
