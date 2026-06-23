package room

import (
	"context"
	"database/sql"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/binhhieutu/panda-meet/apps/api/ent"
	entroom "github.com/binhhieutu/panda-meet/apps/api/ent/room"
	entroommember "github.com/binhhieutu/panda-meet/apps/api/ent/roommember"
	entuser "github.com/binhhieutu/panda-meet/apps/api/ent/user"
	"github.com/google/uuid"
)

func scopedRoomQuery(client *ent.Client, workspaceID, userID uuid.UUID) *ent.RoomQuery {
	return client.Room.Query().
		Select(entroom.FieldID, entroom.FieldWorkspaceID, entroom.FieldName, entroom.FieldType, entroom.FieldCreatedBy, entroom.FieldCreatedAt).
		Where(entroom.WorkspaceID(workspaceID), entroom.HasRoomMembersWith(entroommember.UserID(userID)))
}

func directRoomQuery(client *ent.Client, workspaceID, userID, peerID uuid.UUID) *ent.RoomQuery {
	return client.Room.Query().
		Select(entroom.FieldID, entroom.FieldWorkspaceID, entroom.FieldName, entroom.FieldType, entroom.FieldCreatedBy, entroom.FieldCreatedAt).
		Where(
			entroom.WorkspaceID(workspaceID),
			entroom.TypeEQ(entroom.TypeDirect),
			entroom.HasRoomMembersWith(entroommember.UserID(userID)),
			entroom.HasRoomMembersWith(entroommember.UserID(peerID)),
		).
		Order(entroom.ByCreatedAt(entsql.OrderAsc()), entroom.ByID(entsql.OrderAsc()))
}

func beginSerializableTx(ctx context.Context, client *ent.Client) (*ent.Tx, error) {
	return client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
}

func validateWorkspaceUsers(ctx context.Context, client *ent.Client, workspaceID uuid.UUID, userIDs ...uuid.UUID) error {
	userIDs = uniqueUUIDs(userIDs)
	count, err := client.User.Query().Where(entuser.WorkspaceID(workspaceID), entuser.IDIn(userIDs...)).Count(ctx)
	if err != nil {
		return err
	}
	if count != len(userIDs) {
		return ErrForbidden
	}
	return nil
}

func uniqueUUIDs(values []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(values))
	unique := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		unique = append(unique, value)
	}
	return unique
}

func createRoom(ctx context.Context, client *ent.Client, workspaceID, creatorID uuid.UUID, name string, roomType entroom.Type) (*ent.Room, error) {
	return client.Room.Create().SetWorkspaceID(workspaceID).SetName(name).SetType(roomType).SetCreatedBy(creatorID).Save(ctx)
}

func createRoomMembers(ctx context.Context, client *ent.Client, roomID, ownerID uuid.UUID, memberIDs []uuid.UUID) error {
	for _, memberID := range memberIDs {
		role := entroommember.RoleMember
		if memberID == ownerID {
			role = entroommember.RoleOwner
		}
		if _, err := client.RoomMember.Create().SetRoomID(roomID).SetUserID(memberID).SetRole(role).Save(ctx); err != nil {
			return err
		}
	}
	return nil
}

func mapEntRoom(room *ent.Room) Room {
	return Room{ID: room.ID, WorkspaceID: room.WorkspaceID, Name: room.Name, Type: string(room.Type), CreatedBy: room.CreatedBy, CreatedAt: room.CreatedAt}
}

func directRoomName(userID, peerID uuid.UUID) string {
	left, right := userID.String(), peerID.String()
	if right < left {
		left, right = right, left
	}
	return "direct:" + left + ":" + right
}
