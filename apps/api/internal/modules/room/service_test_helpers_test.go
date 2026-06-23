package room

import (
	"context"

	"github.com/google/uuid"
)

func newFakeRoomRepository() *fakeRoomRepository {
	return &fakeRoomRepository{
		rooms:        make(map[uuid.UUID]Room),
		members:      make(map[uuid.UUID][]uuid.UUID),
		directByPair: make(map[string]uuid.UUID),
	}
}

func (r *fakeRoomRepository) addRoom(room Room, memberIDs ...uuid.UUID) {
	r.rooms[room.ID] = room
	r.members[room.ID] = append([]uuid.UUID(nil), memberIDs...)
}

func (r *fakeRoomRepository) ListRooms(_ context.Context, workspaceID, userID uuid.UUID) ([]Room, error) {
	var rooms []Room
	for _, room := range r.rooms {
		if room.WorkspaceID == workspaceID && r.memberCount(room.ID, userID) > 0 {
			rooms = append(rooms, room)
		}
	}
	return rooms, nil
}

func (r *fakeRoomRepository) GetRoomForMember(_ context.Context, workspaceID, roomID, userID uuid.UUID) (Room, error) {
	room, ok := r.rooms[roomID]
	if !ok || room.WorkspaceID != workspaceID {
		return Room{}, ErrRoomNotFound
	}
	if r.memberCount(roomID, userID) == 0 {
		return Room{}, ErrForbidden
	}
	return room, nil
}

func (r *fakeRoomRepository) EnsureDirectRoom(_ context.Context, workspaceID, userID, peerID uuid.UUID) (Room, error) {
	r.ensureDirectCalls++
	key := fakeDirectPairKey(workspaceID, userID, peerID)
	if roomID, ok := r.directByPair[key]; ok {
		return r.rooms[roomID], nil
	}
	room := Room{
		ID:          uuid.NewSHA1(uuid.NameSpaceOID, []byte(key)),
		WorkspaceID: workspaceID,
		Type:        RoomTypeDirect,
		CreatedBy:   userID,
		CreatedAt:   testCreatedAt,
	}
	r.addRoom(room, userID, peerID)
	r.directByPair[key] = room.ID
	return room, nil
}

func (r *fakeRoomRepository) CreateGroupRoom(_ context.Context, input CreateGroupRoomInput) (Room, error) {
	r.createGroupCalls++
	r.lastGroupInput = input
	room := Room{
		ID:          uuid.NewSHA1(uuid.NameSpaceOID, []byte(input.WorkspaceID.String()+":"+input.Name)),
		WorkspaceID: input.WorkspaceID,
		Name:        input.Name,
		Type:        RoomTypeGroup,
		CreatedBy:   input.CreatorUserID,
		CreatedAt:   testCreatedAt,
	}
	r.addRoom(room, input.MemberUserIDs...)
	return room, nil
}

func (r *fakeRoomRepository) memberCount(roomID, userID uuid.UUID) int {
	count := 0
	for _, memberID := range r.members[roomID] {
		if memberID == userID {
			count++
		}
	}
	return count
}

func countUUID(values []uuid.UUID, want uuid.UUID) int {
	count := 0
	for _, value := range values {
		if value == want {
			count++
		}
	}
	return count
}

func fakeDirectPairKey(workspaceID, userID, peerID uuid.UUID) string {
	left := userID.String()
	right := peerID.String()
	if right < left {
		left, right = right, left
	}
	return workspaceID.String() + ":" + left + ":" + right
}

func mustUUID(value string) uuid.UUID {
	return uuid.MustParse(value)
}
