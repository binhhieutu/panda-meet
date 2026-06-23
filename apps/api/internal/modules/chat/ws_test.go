package chat

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

func TestWSHandlerRejectsMissingOrBadTokenBeforeUpgrade(t *testing.T) {
	tokenMaker := testChatTokenMaker(t)
	validToken := issueChatAccessToken(t, tokenMaker, testUserID, testWorkspaceID)
	handler := newTestWSHandler(t, NewHub(), &fakeWSRoomLister{}, tokenMaker)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	tests := []struct {
		name   string
		path   string
		header http.Header
	}{
		{name: "missing", path: "/ws"},
		{name: "bad query", path: "/ws?access_token=bad"},
		{
			name:   "bad header wins over valid query",
			path:   "/ws?access_token=" + url.QueryEscape(validToken),
			header: http.Header{"Authorization": {"Bearer bad"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn, resp, err := websocket.DefaultDialer.Dial(wsURL(server.URL, tt.path), tt.header)
			if err == nil {
				_ = conn.Close()
				t.Fatal("Dial() error = nil, want unauthorized before upgrade")
			}
			if resp == nil || resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("Dial() response status = %v, want 401", responseStatus(resp))
			}
		})
	}
}

func TestWSHandlerAcceptsQueryTokenAndReceivesSubscribedRoomEvent(t *testing.T) {
	tokenMaker := testChatTokenMaker(t)
	hub := NewHub()
	rooms := &fakeWSRoomLister{rooms: []roompkg.Room{{ID: testRoomID, WorkspaceID: testWorkspaceID}}}
	handler := newTestWSHandler(t, hub, rooms, tokenMaker)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	token := issueChatAccessToken(t, tokenMaker, testUserID, testWorkspaceID)

	conn, resp, err := websocket.DefaultDialer.Dial(wsURL(server.URL, "/ws?access_token="+url.QueryEscape(token)), nil)
	if err != nil {
		t.Fatalf("Dial() error = %v status = %v", err, responseStatus(resp))
	}
	t.Cleanup(func() { _ = conn.Close() })

	message := testChatMessage(testRoomID)
	if err := hub.PublishMessageCreated(context.Background(), message); err != nil {
		t.Fatalf("PublishMessageCreated() error = %v", err)
	}

	var got MessageCreatedEvent
	if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatalf("SetReadDeadline() error = %v", err)
	}
	if err := conn.ReadJSON(&got); err != nil {
		t.Fatalf("ReadJSON() error = %v", err)
	}
	assertMessageCreatedEvent(t, got, message)
	if rooms.workspaceID != testWorkspaceID || rooms.userID != testUserID || rooms.calls != 1 {
		t.Fatalf("ListRooms() call = %#v, want authenticated caller scope", rooms)
	}
}

type fakeWSRoomLister struct {
	workspaceID uuid.UUID
	userID      uuid.UUID
	rooms       []roompkg.Room
	err         error
	calls       int
}

func (l *fakeWSRoomLister) ListRooms(_ context.Context, workspaceID, userID uuid.UUID) ([]roompkg.Room, error) {
	l.calls++
	l.workspaceID = workspaceID
	l.userID = userID
	if l.err != nil {
		return nil, l.err
	}
	return l.rooms, nil
}

func newTestWSHandler(t *testing.T, hub *Hub, rooms RoomLister, tokenMaker *platformauth.TokenMaker) http.Handler {
	t.Helper()
	handler, err := NewWSHandler(WSHandlerConfig{Hub: hub, Rooms: rooms, TokenMaker: tokenMaker})
	if err != nil {
		t.Fatalf("NewWSHandler() error = %v", err)
	}
	return handler
}

func wsURL(baseURL string, path string) string {
	return "ws" + strings.TrimPrefix(baseURL, "http") + path
}

func responseStatus(resp *http.Response) int {
	if resp == nil {
		return 0
	}
	return resp.StatusCode
}
