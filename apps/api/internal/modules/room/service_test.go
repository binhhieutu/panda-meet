package room

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

var testCreatedAt = time.Date(2026, 6, 23, 9, 0, 0, 0, time.UTC)

func TestServiceListRoomsReturnsRoomsForCallerWorkspace(t *testing.T) {
	workspaceID := mustUUID("11111111-1111-1111-1111-111111111111")
	callerID := mustUUID("22222222-2222-2222-2222-222222222222")
	peerID := mustUUID("33333333-3333-3333-3333-333333333333")
	otherWorkspaceID := mustUUID("44444444-4444-4444-4444-444444444444")
	repo := newFakeRoomRepository()
	want := Room{
		ID:          mustUUID("55555555-5555-5555-5555-555555555555"),
		WorkspaceID: workspaceID,
		Type:        RoomTypeDirect,
		CreatedBy:   callerID,
		CreatedAt:   testCreatedAt,
	}
	repo.addRoom(want, callerID, peerID)
	repo.addRoom(Room{ID: mustUUID("66666666-6666-6666-6666-666666666666"), WorkspaceID: otherWorkspaceID}, callerID)
	repo.addRoom(Room{ID: mustUUID("77777777-7777-7777-7777-777777777777"), WorkspaceID: workspaceID}, peerID)
	service := NewService(repo)

	got, err := service.ListRooms(context.Background(), workspaceID, callerID)
	if err != nil {
		t.Fatalf("ListRooms() error = %v", err)
	}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("ListRooms() = %#v, want [%#v]", got, want)
	}
}

func TestServiceGetRoomRejectsNonMember(t *testing.T) {
	workspaceID := mustUUID("11111111-1111-1111-1111-111111111111")
	roomID := mustUUID("55555555-5555-5555-5555-555555555555")
	callerID := mustUUID("22222222-2222-2222-2222-222222222222")
	peerID := mustUUID("33333333-3333-3333-3333-333333333333")
	repo := newFakeRoomRepository()
	repo.addRoom(Room{ID: roomID, WorkspaceID: workspaceID, Type: RoomTypeGroup}, peerID)
	service := NewService(repo)

	_, err := service.GetRoom(context.Background(), workspaceID, roomID, callerID)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("GetRoom() error = %v, want %v", err, ErrForbidden)
	}
}

func TestServiceCreateDirectRoomRejectsSelfPeer(t *testing.T) {
	workspaceID := mustUUID("11111111-1111-1111-1111-111111111111")
	callerID := mustUUID("22222222-2222-2222-2222-222222222222")
	repo := newFakeRoomRepository()
	service := NewService(repo)

	_, err := service.CreateDirectRoom(context.Background(), workspaceID, callerID, callerID)
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("CreateDirectRoom() error = %v, want %v", err, ErrInvalidArgument)
	}
	if repo.ensureDirectCalls != 0 {
		t.Fatalf("EnsureDirectRoom() calls = %d, want 0", repo.ensureDirectCalls)
	}
}

func TestServiceCreateDirectRoomCreatesOrReturnsDirectRoom(t *testing.T) {
	workspaceID := mustUUID("11111111-1111-1111-1111-111111111111")
	callerID := mustUUID("22222222-2222-2222-2222-222222222222")
	peerID := mustUUID("33333333-3333-3333-3333-333333333333")
	repo := newFakeRoomRepository()
	service := NewService(repo)

	got, err := service.CreateDirectRoom(context.Background(), workspaceID, callerID, peerID)
	if err != nil {
		t.Fatalf("CreateDirectRoom() error = %v", err)
	}
	gotAgain, err := service.CreateDirectRoom(context.Background(), workspaceID, callerID, peerID)
	if err != nil {
		t.Fatalf("CreateDirectRoom() second call error = %v", err)
	}
	if got.Type != RoomTypeDirect || gotAgain.ID != got.ID {
		t.Fatalf("CreateDirectRoom() = %#v then %#v, want stable direct room", got, gotAgain)
	}
	if repo.memberCount(got.ID, callerID) != 1 || repo.memberCount(got.ID, peerID) != 1 {
		t.Fatalf("direct room members = %#v, want caller and peer once", repo.members[got.ID])
	}
}

func TestServiceCreateGroupRoomRejectsInvalidInput(t *testing.T) {
	workspaceID := mustUUID("11111111-1111-1111-1111-111111111111")
	callerID := mustUUID("22222222-2222-2222-2222-222222222222")
	peerID := mustUUID("33333333-3333-3333-3333-333333333333")
	tests := []struct {
		name  string
		input CreateGroupRoomInput
	}{
		{name: "blank name", input: CreateGroupRoomInput{WorkspaceID: workspaceID, CreatorUserID: callerID, Name: "  ", MemberUserIDs: []uuid.UUID{peerID}}},
		{name: "nil members", input: CreateGroupRoomInput{WorkspaceID: workspaceID, CreatorUserID: callerID, Name: "Planning"}},
		{name: "empty members", input: CreateGroupRoomInput{WorkspaceID: workspaceID, CreatorUserID: callerID, Name: "Planning", MemberUserIDs: []uuid.UUID{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRoomRepository()
			service := NewService(repo)

			_, err := service.CreateGroupRoom(context.Background(), tt.input)
			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("CreateGroupRoom() error = %v, want %v", err, ErrInvalidArgument)
			}
			if repo.createGroupCalls != 0 {
				t.Fatalf("CreateGroupRoom() repository calls = %d, want 0", repo.createGroupCalls)
			}
		})
	}
}

func TestServiceCreateGroupRoomIncludesCallerOnce(t *testing.T) {
	workspaceID := mustUUID("11111111-1111-1111-1111-111111111111")
	callerID := mustUUID("22222222-2222-2222-2222-222222222222")
	peerID := mustUUID("33333333-3333-3333-3333-333333333333")
	tests := []struct {
		name      string
		memberIDs []uuid.UUID
	}{
		{name: "omitted caller", memberIDs: []uuid.UUID{peerID, peerID}},
		{name: "duplicated caller", memberIDs: []uuid.UUID{peerID, callerID, callerID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRoomRepository()
			service := NewService(repo)

			got, err := service.CreateGroupRoom(context.Background(), CreateGroupRoomInput{
				WorkspaceID:   workspaceID,
				CreatorUserID: callerID,
				Name:          "  Planning  ",
				MemberUserIDs: tt.memberIDs,
			})
			if err != nil {
				t.Fatalf("CreateGroupRoom() error = %v", err)
			}
			if got.Name != "Planning" || got.Type != RoomTypeGroup || got.CreatedBy != callerID {
				t.Fatalf("CreateGroupRoom() = %#v, want trimmed group room by caller", got)
			}
			if countUUID(repo.lastGroupInput.MemberUserIDs, callerID) != 1 || countUUID(repo.lastGroupInput.MemberUserIDs, peerID) != 1 {
				t.Fatalf("repository members = %#v, want caller and peer once", repo.lastGroupInput.MemberUserIDs)
			}
		})
	}
}

type fakeRoomRepository struct {
	rooms             map[uuid.UUID]Room
	members           map[uuid.UUID][]uuid.UUID
	directByPair      map[string]uuid.UUID
	ensureDirectCalls int
	createGroupCalls  int
	lastGroupInput    CreateGroupRoomInput
}
