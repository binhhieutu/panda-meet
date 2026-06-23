package chat

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/rpcauth"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type chatService interface {
	SendMessage(ctx context.Context, input SendMessageInput) (Message, error)
	ListMessages(ctx context.Context, input ListMessagesInput) (MessagePage, error)
}

type rpcHandler struct {
	service    chatService
	tokenMaker *platformauth.TokenMaker
}

// NewRPCHandler builds the ConnectRPC ChatService handler and route pattern.
func NewRPCHandler(service chatService, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	if isNilDependency(service) {
		return "", nil, errors.New("chat rpc service is nil")
	}
	if tokenMaker == nil {
		return "", nil, errors.New("chat rpc token maker is nil")
	}
	path, handler := meetv1connect.NewChatServiceHandler(&rpcHandler{
		service:    service,
		tokenMaker: tokenMaker,
	})
	return path, handler, nil
}

func (h *rpcHandler) SendMessage(ctx context.Context, req *connect.Request[meetv1.SendMessageRequest]) (*connect.Response[meetv1.SendMessageResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	roomID, err := parseChatUUID(req.Msg.GetRoomId())
	if err != nil {
		return nil, err
	}
	body, err := parseChatBody(req.Msg.GetBody())
	if err != nil {
		return nil, err
	}
	message, err := h.service.SendMessage(ctx, SendMessageInput{
		WorkspaceID: claims.WorkspaceID, RoomID: roomID, SenderID: claims.UserID, Body: body,
	})
	if err != nil {
		return nil, chatRPCError(err)
	}
	return connect.NewResponse(&meetv1.SendMessageResponse{Message: newRPCMessage(message)}), nil
}

func (h *rpcHandler) ListMessages(ctx context.Context, req *connect.Request[meetv1.ListMessagesRequest]) (*connect.Response[meetv1.ListMessagesResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	roomID, err := parseChatUUID(req.Msg.GetRoomId())
	if err != nil {
		return nil, err
	}
	pageSize, pageToken, err := parseListPageArgs(req.Msg.GetPageSize(), req.Msg.GetPageToken())
	if err != nil {
		return nil, err
	}
	page, err := h.service.ListMessages(ctx, ListMessagesInput{
		WorkspaceID: claims.WorkspaceID, RoomID: roomID, UserID: claims.UserID,
		PageSize: pageSize, PageToken: pageToken,
	})
	if err != nil {
		return nil, chatRPCError(err)
	}
	return connect.NewResponse(&meetv1.ListMessagesResponse{
		Messages: newRPCMessages(page.Messages), NextPageToken: page.NextPageToken,
	}), nil
}

func parseChatUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidArgument)
	}
	return id, nil
}

func parseChatBody(value string) (string, error) {
	body := strings.TrimSpace(value)
	if body == "" {
		return "", connect.NewError(connect.CodeInvalidArgument, ErrInvalidArgument)
	}
	return body, nil
}

func parseListPageArgs(size int32, token string) (int, string, error) {
	if size < 0 {
		return 0, "", connect.NewError(connect.CodeInvalidArgument, ErrInvalidArgument)
	}
	token = strings.TrimSpace(token)
	if _, err := decodePageToken(token); err != nil {
		return 0, "", connect.NewError(connect.CodeInvalidArgument, ErrInvalidArgument)
	}
	return int(size), token, nil
}

func chatRPCError(err error) error {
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

func newRPCMessages(messages []Message) []*meetv1.ChatMessage {
	out := make([]*meetv1.ChatMessage, 0, len(messages))
	for _, message := range messages {
		out = append(out, newRPCMessage(message))
	}
	return out
}

func newRPCMessage(message Message) *meetv1.ChatMessage {
	return &meetv1.ChatMessage{
		Id:          message.ID.String(),
		WorkspaceId: message.WorkspaceID.String(),
		RoomId:      message.RoomID.String(),
		SenderId:    message.SenderID.String(),
		Body:        message.Body,
		CreatedAt:   timestamppb.New(message.CreatedAt),
	}
}
