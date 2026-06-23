package room

import (
	"context"
	"errors"
	"net/http"
	"reflect"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/rpcauth"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type roomService interface {
	ListRooms(ctx context.Context, workspaceID, userID uuid.UUID) ([]Room, error)
	GetRoom(ctx context.Context, workspaceID, roomID, userID uuid.UUID) (Room, error)
	CreateDirectRoom(ctx context.Context, workspaceID, userID, peerID uuid.UUID) (Room, error)
	CreateGroupRoom(ctx context.Context, input CreateGroupRoomInput) (Room, error)
}

type rpcHandler struct {
	service    roomService
	tokenMaker *platformauth.TokenMaker
}

// NewRPCHandler builds the ConnectRPC RoomService handler and route pattern.
func NewRPCHandler(service roomService, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	if isNilRoomService(service) {
		return "", nil, errors.New("room rpc service is nil")
	}
	if tokenMaker == nil {
		return "", nil, errors.New("room rpc token maker is nil")
	}
	path, handler := meetv1connect.NewRoomServiceHandler(&rpcHandler{
		service:    service,
		tokenMaker: tokenMaker,
	})
	return path, handler, nil
}

func (h *rpcHandler) ListRooms(ctx context.Context, req *connect.Request[meetv1.ListRoomsRequest]) (*connect.Response[meetv1.ListRoomsResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	rooms, err := h.service.ListRooms(ctx, claims.WorkspaceID, claims.UserID)
	if err != nil {
		return nil, roomRPCError(err)
	}
	return connect.NewResponse(&meetv1.ListRoomsResponse{Rooms: newRPCRooms(rooms)}), nil
}

func (h *rpcHandler) GetRoom(ctx context.Context, req *connect.Request[meetv1.GetRoomRequest]) (*connect.Response[meetv1.GetRoomResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	roomID, err := parseRoomUUID(req.Msg.GetRoomId())
	if err != nil {
		return nil, err
	}
	room, err := h.service.GetRoom(ctx, claims.WorkspaceID, roomID, claims.UserID)
	if err != nil {
		return nil, roomRPCError(err)
	}
	return connect.NewResponse(&meetv1.GetRoomResponse{Room: newRPCRoom(room)}), nil
}

func (h *rpcHandler) CreateDirectRoom(ctx context.Context, req *connect.Request[meetv1.CreateDirectRoomRequest]) (*connect.Response[meetv1.CreateDirectRoomResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	peerID, err := parseRoomUUID(req.Msg.GetPeerUserId())
	if err != nil {
		return nil, err
	}
	room, err := h.service.CreateDirectRoom(ctx, claims.WorkspaceID, claims.UserID, peerID)
	if err != nil {
		return nil, roomRPCError(err)
	}
	return connect.NewResponse(&meetv1.CreateDirectRoomResponse{Room: newRPCRoom(room)}), nil
}

func (h *rpcHandler) CreateGroupRoom(ctx context.Context, req *connect.Request[meetv1.CreateGroupRoomRequest]) (*connect.Response[meetv1.CreateGroupRoomResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	memberIDs, err := parseRoomUUIDs(req.Msg.GetMemberUserIds())
	if err != nil {
		return nil, err
	}
	room, err := h.service.CreateGroupRoom(ctx, CreateGroupRoomInput{
		WorkspaceID:   claims.WorkspaceID,
		CreatorUserID: claims.UserID,
		Name:          req.Msg.GetName(),
		MemberUserIDs: memberIDs,
	})
	if err != nil {
		return nil, roomRPCError(err)
	}
	return connect.NewResponse(&meetv1.CreateGroupRoomResponse{Room: newRPCRoom(room)}), nil
}

func parseRoomUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidArgument)
	}
	return id, nil
}

func parseRoomUUIDs(values []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		id, err := parseRoomUUID(value)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func roomRPCError(err error) error {
	switch {
	case errors.Is(err, ErrInvalidArgument):
		return connect.NewError(connect.CodeInvalidArgument, ErrInvalidArgument)
	case errors.Is(err, ErrRoomNotFound):
		return connect.NewError(connect.CodeNotFound, ErrRoomNotFound)
	case errors.Is(err, ErrForbidden):
		return connect.NewError(connect.CodePermissionDenied, ErrForbidden)
	default:
		return connect.NewError(connect.CodeInternal, errors.New("internal error"))
	}
}

func newRPCRooms(rooms []Room) []*meetv1.Room {
	out := make([]*meetv1.Room, 0, len(rooms))
	for _, room := range rooms {
		out = append(out, newRPCRoom(room))
	}
	return out
}

func newRPCRoom(room Room) *meetv1.Room {
	return &meetv1.Room{
		Id:          room.ID.String(),
		WorkspaceId: room.WorkspaceID.String(),
		Name:        room.Name,
		Type:        newRPCRoomType(room.Type),
		CreatedBy:   room.CreatedBy.String(),
		CreatedAt:   timestamppb.New(room.CreatedAt),
	}
}

func newRPCRoomType(roomType string) meetv1.RoomType {
	switch roomType {
	case RoomTypeDirect:
		return meetv1.RoomType_ROOM_TYPE_DIRECT
	case RoomTypeGroup:
		return meetv1.RoomType_ROOM_TYPE_GROUP
	default:
		return meetv1.RoomType_ROOM_TYPE_UNSPECIFIED
	}
}

func isNilRoomService(service roomService) bool {
	if service == nil {
		return true
	}
	value := reflect.ValueOf(service)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
