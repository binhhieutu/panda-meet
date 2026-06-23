package chat

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

type chatRPCClient = meetv1connect.ChatServiceClient

type fakeChatService struct {
	input     SendMessageInput
	listInput ListMessagesInput
	message   Message
	page      MessagePage
	err       error
	sendCalls int
	listCalls int
}

func (s *fakeChatService) SendMessage(_ context.Context, input SendMessageInput) (Message, error) {
	s.sendCalls++
	s.input = input
	return s.message, s.err
}

func (s *fakeChatService) ListMessages(_ context.Context, input ListMessagesInput) (MessagePage, error) {
	s.listCalls++
	s.listInput = input
	return s.page, s.err
}

func newChatRPCClient(t *testing.T, service chatService, tokenMaker *platformauth.TokenMaker) chatRPCClient {
	t.Helper()
	path, handler, err := NewRPCHandler(service, tokenMaker)
	if err != nil {
		t.Fatalf("NewRPCHandler() error = %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return meetv1connect.NewChatServiceClient(server.Client(), server.URL)
}

func testChatTokenMaker(t *testing.T) *platformauth.TokenMaker {
	t.Helper()
	maker, err := platformauth.NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	return maker
}

func issueChatAccessToken(t *testing.T, maker *platformauth.TokenMaker, userID, workspaceID uuid.UUID) string {
	t.Helper()
	token, err := maker.IssueAccessToken(platformauth.TokenSubject{
		UserID: userID.String(), WorkspaceID: workspaceID.String(), Email: "chat@panda.test",
	}, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}
	return token
}

func withChatBearer[T any](req *connect.Request[T], token string) *connect.Request[T] {
	if token != "" {
		req.Header().Set("Authorization", "Bearer "+token)
	}
	return req
}

func assertChatRPCCode(t *testing.T, err error, want connect.Code, call string) {
	t.Helper()
	if connect.CodeOf(err) != want {
		t.Fatalf("%s code = %s, want %s (err %v)", call, connect.CodeOf(err), want, err)
	}
}

func assertRPCMessage(t *testing.T, got *meetv1.ChatMessage, want Message) {
	t.Helper()
	if got.GetId() != want.ID.String() || got.GetWorkspaceId() != want.WorkspaceID.String() ||
		got.GetRoomId() != want.RoomID.String() || got.GetSenderId() != want.SenderID.String() ||
		got.GetBody() != want.Body || !got.GetCreatedAt().AsTime().Equal(want.CreatedAt) {
		t.Fatalf("chat message = %#v, want mapped domain message", got)
	}
}
