package room

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/google/uuid"
)

func TestRPCGetRoomUsesBearerIdentity(t *testing.T) {
	workspaceID := uuid.New()
	callerID := uuid.New()
	roomID := uuid.New()
	tokenMaker := testRoomTokenMaker(t)
	token := issueRoomAccessToken(t, tokenMaker, callerID, workspaceID)
	service := &fakeRoomService{room: Room{ID: roomID, WorkspaceID: workspaceID, Type: RoomTypeDirect, CreatedBy: callerID, CreatedAt: testCreatedAt}}
	client := newRoomRPCClient(t, service, tokenMaker)

	resp, err := client.GetRoom(context.Background(), withBearer(connect.NewRequest(&meetv1.GetRoomRequest{RoomId: roomID.String()}), token))
	if err != nil {
		t.Fatalf("GetRoom() error = %v", err)
	}
	if service.workspaceID != workspaceID || service.userID != callerID || service.roomID != roomID {
		t.Fatalf("service input = (%s, %s, %s), want claims and room id", service.workspaceID, service.userID, service.roomID)
	}
	if resp.Msg.GetRoom().GetType() != meetv1.RoomType_ROOM_TYPE_DIRECT {
		t.Fatalf("GetRoom() type = %s, want direct", resp.Msg.GetRoom().GetType())
	}
}

func TestRPCCreateDirectRoomUsesBearerIdentity(t *testing.T) {
	workspaceID := uuid.New()
	callerID := uuid.New()
	peerID := uuid.New()
	tokenMaker := testRoomTokenMaker(t)
	token := issueRoomAccessToken(t, tokenMaker, callerID, workspaceID)
	service := &fakeRoomService{room: Room{ID: uuid.New(), WorkspaceID: workspaceID, Type: RoomTypeDirect, CreatedBy: callerID, CreatedAt: testCreatedAt}}
	client := newRoomRPCClient(t, service, tokenMaker)

	_, err := client.CreateDirectRoom(context.Background(), withBearer(connect.NewRequest(&meetv1.CreateDirectRoomRequest{PeerUserId: peerID.String()}), token))
	if err != nil {
		t.Fatalf("CreateDirectRoom() error = %v", err)
	}
	if service.workspaceID != workspaceID || service.userID != callerID || service.peerID != peerID {
		t.Fatalf("service input = (%s, %s, %s), want claims and peer id", service.workspaceID, service.userID, service.peerID)
	}
}

func TestRPCCreateGroupRoomUsesBearerIdentity(t *testing.T) {
	workspaceID := uuid.New()
	callerID := uuid.New()
	memberID := uuid.New()
	tokenMaker := testRoomTokenMaker(t)
	token := issueRoomAccessToken(t, tokenMaker, callerID, workspaceID)
	service := &fakeRoomService{room: Room{ID: uuid.New(), WorkspaceID: workspaceID, Name: "Launch", Type: RoomTypeGroup, CreatedBy: callerID, CreatedAt: testCreatedAt}}
	client := newRoomRPCClient(t, service, tokenMaker)

	_, err := client.CreateGroupRoom(context.Background(), withBearer(connect.NewRequest(&meetv1.CreateGroupRoomRequest{
		Name:          "Launch",
		MemberUserIds: []string{memberID.String()},
	}), token))
	if err != nil {
		t.Fatalf("CreateGroupRoom() error = %v", err)
	}
	input := service.groupInput
	if input.WorkspaceID != workspaceID || input.CreatorUserID != callerID || input.Name != "Launch" ||
		len(input.MemberUserIDs) != 1 || input.MemberUserIDs[0] != memberID {
		t.Fatalf("service input = %#v, want claims and member ids", input)
	}
}

func TestRPCCreateDirectRoomRejectsInvalidPeerID(t *testing.T) {
	tokenMaker := testRoomTokenMaker(t)
	token := issueRoomAccessToken(t, tokenMaker, uuid.New(), uuid.New())
	service := &fakeRoomService{}
	client := newRoomRPCClient(t, service, tokenMaker)

	_, err := client.CreateDirectRoom(context.Background(), withBearer(connect.NewRequest(&meetv1.CreateDirectRoomRequest{PeerUserId: "bad-peer"}), token))
	assertRoomRPCCode(t, err, connect.CodeInvalidArgument, "CreateDirectRoom()")
	if service.calls != 0 {
		t.Fatalf("service calls = %d, want 0", service.calls)
	}
}

func TestRPCCreateGroupRoomRejectsInvalidMemberID(t *testing.T) {
	tokenMaker := testRoomTokenMaker(t)
	token := issueRoomAccessToken(t, tokenMaker, uuid.New(), uuid.New())
	service := &fakeRoomService{}
	client := newRoomRPCClient(t, service, tokenMaker)

	_, err := client.CreateGroupRoom(context.Background(), withBearer(connect.NewRequest(&meetv1.CreateGroupRoomRequest{
		Name:          "Launch",
		MemberUserIds: []string{uuid.NewString(), "bad-member"},
	}), token))
	assertRoomRPCCode(t, err, connect.CodeInvalidArgument, "CreateGroupRoom()")
	if service.calls != 0 {
		t.Fatalf("service calls = %d, want 0", service.calls)
	}
}
