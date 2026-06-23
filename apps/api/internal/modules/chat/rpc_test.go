package chat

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
	var typedNil *fakeChatService
	cases := []struct {
		name       string
		service    chatService
		tokenMaker *platformauth.TokenMaker
	}{
		{name: "nil service", tokenMaker: testChatTokenMaker(t)},
		{name: "typed nil service", service: typedNil, tokenMaker: testChatTokenMaker(t)},
		{name: "nil token maker", service: &fakeChatService{}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := NewRPCHandler(tt.service, tt.tokenMaker); err == nil {
				t.Fatal("NewRPCHandler() error = nil, want error")
			}
		})
	}
}

func TestRPCMissingBearerReturnsUnauthenticatedWithoutServiceCall(t *testing.T) {
	service := &fakeChatService{}
	client := newChatRPCClient(t, service, testChatTokenMaker(t))

	_, err := client.ListMessages(context.Background(), connect.NewRequest(&meetv1.ListMessagesRequest{
		RoomId: uuid.NewString(),
	}))

	assertChatRPCCode(t, err, connect.CodeUnauthenticated, "ListMessages()")
	if service.listCalls != 0 || service.sendCalls != 0 {
		t.Fatalf("service calls = list %d send %d, want 0", service.listCalls, service.sendCalls)
	}
}

func TestRPCRejectsInvalidInputWithoutServiceCall(t *testing.T) {
	tokenMaker := testChatTokenMaker(t)
	token := issueChatAccessToken(t, tokenMaker, uuid.New(), uuid.New())
	tests := []struct {
		name string
		call func(chatRPCClient) error
	}{
		{name: "invalid room id", call: func(client chatRPCClient) error {
			_, err := client.SendMessage(context.Background(), withChatBearer(connect.NewRequest(&meetv1.SendMessageRequest{
				RoomId: "bad", Body: "hello",
			}), token))
			return err
		}},
		{name: "blank body", call: func(client chatRPCClient) error {
			_, err := client.SendMessage(context.Background(), withChatBearer(connect.NewRequest(&meetv1.SendMessageRequest{
				RoomId: uuid.NewString(), Body: "  ",
			}), token))
			return err
		}},
		{name: "negative page size", call: func(client chatRPCClient) error {
			_, err := client.ListMessages(context.Background(), withChatBearer(connect.NewRequest(&meetv1.ListMessagesRequest{
				RoomId: uuid.NewString(), PageSize: -1,
			}), token))
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeChatService{}
			client := newChatRPCClient(t, service, tokenMaker)

			err := tt.call(client)

			assertChatRPCCode(t, err, connect.CodeInvalidArgument, tt.name)
			if service.listCalls != 0 || service.sendCalls != 0 {
				t.Fatalf("service calls = list %d send %d, want 0", service.listCalls, service.sendCalls)
			}
		})
	}
}

func TestRPCSendMessageMapsSuccess(t *testing.T) {
	tokenMaker := testChatTokenMaker(t)
	userID, workspaceID := uuid.New(), uuid.New()
	token := issueChatAccessToken(t, tokenMaker, userID, workspaceID)
	message := Message{ID: uuid.New(), WorkspaceID: workspaceID, RoomID: uuid.New(), SenderID: userID, Body: "hello", CreatedAt: testMessageCreatedAt}
	service := &fakeChatService{message: message}
	client := newChatRPCClient(t, service, tokenMaker)

	got, err := client.SendMessage(context.Background(), withChatBearer(connect.NewRequest(&meetv1.SendMessageRequest{
		RoomId: message.RoomID.String(), Body: "  hello  ",
	}), token))

	if err != nil {
		t.Fatalf("SendMessage() error = %v", err)
	}
	assertRPCMessage(t, got.Msg.GetMessage(), message)
	if service.input.WorkspaceID != workspaceID || service.input.SenderID != userID ||
		service.input.RoomID != message.RoomID || service.input.Body != "hello" {
		t.Fatalf("service input = %#v, want claims, room id, and trimmed body", service.input)
	}
}

func TestRPCListMessagesMapsSuccess(t *testing.T) {
	tokenMaker := testChatTokenMaker(t)
	userID, workspaceID, roomID := uuid.New(), uuid.New(), uuid.New()
	token := issueChatAccessToken(t, tokenMaker, userID, workspaceID)
	message := Message{ID: uuid.New(), WorkspaceID: workspaceID, RoomID: roomID, SenderID: userID, Body: "hello", CreatedAt: testMessageCreatedAt}
	pageToken, err := encodePageToken(message)
	if err != nil {
		t.Fatalf("encodePageToken() error = %v", err)
	}
	service := &fakeChatService{page: MessagePage{Messages: []Message{message}, NextPageToken: "next"}}
	client := newChatRPCClient(t, service, tokenMaker)

	got, err := client.ListMessages(context.Background(), withChatBearer(connect.NewRequest(&meetv1.ListMessagesRequest{
		RoomId: roomID.String(), PageSize: 25, PageToken: pageToken,
	}), token))

	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	if len(got.Msg.GetMessages()) != 1 || got.Msg.GetNextPageToken() != "next" {
		t.Fatalf("ListMessages() = %#v, want one message and next token", got.Msg)
	}
	assertRPCMessage(t, got.Msg.GetMessages()[0], message)
	if service.listInput.PageSize != 25 || service.listInput.PageToken != pageToken {
		t.Fatalf("service list input = %#v, want page args", service.listInput)
	}
}

func TestRPCMapsChatServiceDomainErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code connect.Code
	}{
		{name: "invalid argument", err: ErrInvalidArgument, code: connect.CodeInvalidArgument},
		{name: "room not found", err: ErrRoomNotFound, code: connect.CodeNotFound},
		{name: "forbidden", err: ErrForbidden, code: connect.CodePermissionDenied},
		{name: "room lookup failed", err: ErrRoomLookupFailed, code: connect.CodeInternal},
		{name: "message store failed", err: ErrMessageStoreFailed, code: connect.CodeInternal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenMaker := testChatTokenMaker(t)
			token := issueChatAccessToken(t, tokenMaker, uuid.New(), uuid.New())
			service := &fakeChatService{err: tt.err}
			client := newChatRPCClient(t, service, tokenMaker)

			_, err := client.SendMessage(context.Background(), withChatBearer(connect.NewRequest(&meetv1.SendMessageRequest{
				RoomId: uuid.NewString(), Body: "hello",
			}), token))

			assertChatRPCCode(t, err, tt.code, "SendMessage()")
		})
	}
}

func TestRPCRedactsUnexpectedServiceErrors(t *testing.T) {
	tokenMaker := testChatTokenMaker(t)
	token := issueChatAccessToken(t, tokenMaker, uuid.New(), uuid.New())
	service := &fakeChatService{err: errors.New("database password leaked")}
	client := newChatRPCClient(t, service, tokenMaker)

	_, err := client.SendMessage(context.Background(), withChatBearer(connect.NewRequest(&meetv1.SendMessageRequest{
		RoomId: uuid.NewString(), Body: "hello",
	}), token))

	assertChatRPCCode(t, err, connect.CodeInternal, "SendMessage()")
	if strings.Contains(err.Error(), "database password leaked") {
		t.Fatalf("SendMessage() error = %q, want redacted internal error", err.Error())
	}
}
