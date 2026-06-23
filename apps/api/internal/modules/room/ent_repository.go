package room

import (
	"context"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/binhhieutu/panda-meet/apps/api/ent"
	entroom "github.com/binhhieutu/panda-meet/apps/api/ent/room"
	"github.com/google/uuid"
)

// EntRepository persists room data through Ent.
type EntRepository struct {
	client *ent.Client
}

// NewEntRepository creates an Ent-backed room repository.
func NewEntRepository(client *ent.Client) *EntRepository {
	return &EntRepository{client: client}
}

// ListRooms returns workspace rooms where userID has room membership.
func (r *EntRepository) ListRooms(ctx context.Context, workspaceID, userID uuid.UUID) ([]Room, error) {
	rooms, err := scopedRoomQuery(r.client, workspaceID, userID).
		Order(entroom.ByCreatedAt(entsql.OrderDesc()), entroom.ByID(entsql.OrderAsc())).
		All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Room, 0, len(rooms))
	for _, room := range rooms {
		out = append(out, mapEntRoom(room))
	}
	return out, nil
}

// GetRoomForMember returns a room only when userID belongs to it.
func (r *EntRepository) GetRoomForMember(ctx context.Context, workspaceID, roomID, userID uuid.UUID) (Room, error) {
	room, err := scopedRoomQuery(r.client, workspaceID, userID).
		Where(entroom.ID(roomID)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return Room{}, ErrRoomNotFound
	}
	if err != nil {
		return Room{}, err
	}
	return mapEntRoom(room), nil
}

// EnsureDirectRoom returns an existing direct room or creates one for both users.
func (r *EntRepository) EnsureDirectRoom(ctx context.Context, workspaceID, userID, peerID uuid.UUID) (Room, error) {
	tx, err := beginSerializableTx(ctx, r.client)
	if err != nil {
		return Room{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	if err := validateWorkspaceUsers(ctx, tx.Client(), workspaceID, userID, peerID); err != nil {
		return Room{}, err
	}

	room, err := directRoomQuery(tx.Client(), workspaceID, userID, peerID).First(ctx)
	if err == nil {
		if err := tx.Commit(); err != nil {
			return Room{}, err
		}
		committed = true
		return mapEntRoom(room), nil
	}
	if !ent.IsNotFound(err) {
		return Room{}, err
	}

	room, err = createRoom(ctx, tx.Client(), workspaceID, userID, directRoomName(userID, peerID), entroom.TypeDirect)
	if err != nil {
		return Room{}, err
	}
	if err := createRoomMembers(ctx, tx.Client(), room.ID, userID, []uuid.UUID{userID, peerID}); err != nil {
		return Room{}, err
	}
	if err := tx.Commit(); err != nil {
		return Room{}, err
	}
	committed = true
	return mapEntRoom(room), nil
}

// CreateGroupRoom creates a group room and inserts all requested memberships.
func (r *EntRepository) CreateGroupRoom(ctx context.Context, input CreateGroupRoomInput) (Room, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return Room{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	if err := validateWorkspaceUsers(ctx, tx.Client(), input.WorkspaceID, append([]uuid.UUID{input.CreatorUserID}, input.MemberUserIDs...)...); err != nil {
		return Room{}, err
	}

	room, err := createRoom(ctx, tx.Client(), input.WorkspaceID, input.CreatorUserID, input.Name, entroom.TypeGroup)
	if err != nil {
		return Room{}, err
	}
	if err := createRoomMembers(ctx, tx.Client(), room.ID, input.CreatorUserID, input.MemberUserIDs); err != nil {
		return Room{}, err
	}
	if err := tx.Commit(); err != nil {
		return Room{}, err
	}
	committed = true
	return mapEntRoom(room), nil
}
