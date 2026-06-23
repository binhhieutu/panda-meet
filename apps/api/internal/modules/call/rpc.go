package call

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

type callService interface {
	StartDirectCall(ctx context.Context, workspaceID, userID, peerID uuid.UUID) (CallSession, LiveKitJoin, error)
	StartGroupCall(ctx context.Context, workspaceID, roomID, userID uuid.UUID) (CallSession, LiveKitJoin, error)
	JoinCall(ctx context.Context, workspaceID, callID, userID uuid.UUID) (CallSession, LiveKitJoin, error)
	EndCall(ctx context.Context, workspaceID, callID, userID uuid.UUID) (CallSession, error)
}

type rpcHandler struct {
	service    callService
	tokenMaker *platformauth.TokenMaker
}

// NewRPCHandler builds the ConnectRPC CallService handler and route pattern.
func NewRPCHandler(service callService, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	if isNilCallService(service) {
		return "", nil, errors.New("call rpc service is nil")
	}
	if tokenMaker == nil {
		return "", nil, errors.New("call rpc token maker is nil")
	}
	path, handler := meetv1connect.NewCallServiceHandler(&rpcHandler{
		service:    service,
		tokenMaker: tokenMaker,
	})
	return path, handler, nil
}

func (h *rpcHandler) StartDirectCall(ctx context.Context, req *connect.Request[meetv1.StartDirectCallRequest]) (*connect.Response[meetv1.StartDirectCallResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	peerID, err := parseCallUUID(req.Msg.GetPeerUserId())
	if err != nil {
		return nil, err
	}
	call, join, err := h.service.StartDirectCall(ctx, claims.WorkspaceID, claims.UserID, peerID)
	if err != nil {
		return nil, callRPCError(err)
	}
	return connect.NewResponse(&meetv1.StartDirectCallResponse{Call: newRPCCallSession(call), Livekit: newRPCLiveKitJoin(join)}), nil
}

func (h *rpcHandler) StartGroupCall(ctx context.Context, req *connect.Request[meetv1.StartGroupCallRequest]) (*connect.Response[meetv1.StartGroupCallResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	roomID, err := parseCallUUID(req.Msg.GetRoomId())
	if err != nil {
		return nil, err
	}
	call, join, err := h.service.StartGroupCall(ctx, claims.WorkspaceID, roomID, claims.UserID)
	if err != nil {
		return nil, callRPCError(err)
	}
	return connect.NewResponse(&meetv1.StartGroupCallResponse{Call: newRPCCallSession(call), Livekit: newRPCLiveKitJoin(join)}), nil
}

func (h *rpcHandler) JoinCall(ctx context.Context, req *connect.Request[meetv1.JoinCallRequest]) (*connect.Response[meetv1.JoinCallResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	callID, err := parseCallUUID(req.Msg.GetCallSessionId())
	if err != nil {
		return nil, err
	}
	call, join, err := h.service.JoinCall(ctx, claims.WorkspaceID, callID, claims.UserID)
	if err != nil {
		return nil, callRPCError(err)
	}
	return connect.NewResponse(&meetv1.JoinCallResponse{Call: newRPCCallSession(call), Livekit: newRPCLiveKitJoin(join)}), nil
}

func (h *rpcHandler) EndCall(ctx context.Context, req *connect.Request[meetv1.EndCallRequest]) (*connect.Response[meetv1.EndCallResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	callID, err := parseCallUUID(req.Msg.GetCallSessionId())
	if err != nil {
		return nil, err
	}
	call, err := h.service.EndCall(ctx, claims.WorkspaceID, callID, claims.UserID)
	if err != nil {
		return nil, callRPCError(err)
	}
	return connect.NewResponse(&meetv1.EndCallResponse{Call: newRPCCallSession(call)}), nil
}

func parseCallUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidArgument)
	}
	return id, nil
}

func callRPCError(err error) error {
	switch {
	case errors.Is(err, ErrCallNotFound):
		return connect.NewError(connect.CodeNotFound, ErrCallNotFound)
	case errors.Is(err, ErrForbidden):
		return connect.NewError(connect.CodePermissionDenied, ErrForbidden)
	case errors.Is(err, ErrInvalidArgument), errors.Is(err, ErrCallEnded):
		return connect.NewError(connect.CodeInvalidArgument, ErrInvalidArgument)
	default:
		return connect.NewError(connect.CodeInternal, errors.New("internal error"))
	}
}

func newRPCCallSession(call CallSession) *meetv1.CallSession {
	var endedAt *timestamppb.Timestamp
	if call.EndedAt != nil {
		endedAt = timestamppb.New(*call.EndedAt)
	}
	return &meetv1.CallSession{
		Id:              call.ID.String(),
		WorkspaceId:     call.WorkspaceID.String(),
		RoomId:          call.RoomID.String(),
		LivekitRoomName: call.LiveKitRoomName,
		Type:            newRPCCallType(call.Type),
		Status:          newRPCCallStatus(call.Status),
		StartedBy:       call.StartedBy.String(),
		StartedAt:       timestamppb.New(call.StartedAt),
		EndedAt:         endedAt,
	}
}

func newRPCLiveKitJoin(join LiveKitJoin) *meetv1.LiveKitJoin {
	return &meetv1.LiveKitJoin{
		RoomName:            join.RoomName,
		ParticipantIdentity: join.ParticipantIdentity,
		Token:               join.Token,
		Url:                 join.URL,
	}
}

func newRPCCallType(callType string) meetv1.RoomType {
	switch callType {
	case CallTypeDirect:
		return meetv1.RoomType_ROOM_TYPE_DIRECT
	case CallTypeGroup:
		return meetv1.RoomType_ROOM_TYPE_GROUP
	default:
		return meetv1.RoomType_ROOM_TYPE_UNSPECIFIED
	}
}

func newRPCCallStatus(status string) meetv1.CallStatus {
	switch status {
	case CallStatusActive:
		return meetv1.CallStatus_CALL_STATUS_ACTIVE
	case CallStatusEnded:
		return meetv1.CallStatus_CALL_STATUS_ENDED
	default:
		return meetv1.CallStatus_CALL_STATUS_UNSPECIFIED
	}
}

func isNilCallService(service callService) bool {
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
