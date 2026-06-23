package chat

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/rpcauth"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const wsWriteTimeout = 5 * time.Second

// RoomLister lists rooms visible to an authenticated user.
type RoomLister interface {
	ListRooms(ctx context.Context, workspaceID, userID uuid.UUID) ([]roompkg.Room, error)
}

type eventWriter interface {
	SetWriteDeadline(time.Time) error
	WriteJSON(any) error
}

// WSHandlerConfig contains dependencies for the chat websocket handler.
type WSHandlerConfig struct {
	Hub        *Hub
	Rooms      RoomLister
	TokenMaker *platformauth.TokenMaker
}

type wsHandler struct {
	hub        *Hub
	rooms      RoomLister
	tokenMaker *platformauth.TokenMaker
	upgrader   websocket.Upgrader
}

// NewWSHandler creates an authenticated chat realtime websocket handler.
func NewWSHandler(config WSHandlerConfig) (http.Handler, error) {
	if config.Hub == nil {
		return nil, errors.New("chat websocket hub is nil")
	}
	if isNilDependency(config.Rooms) {
		return nil, errors.New("chat websocket rooms is nil")
	}
	if config.TokenMaker == nil {
		return nil, errors.New("chat websocket token maker is nil")
	}
	return &wsHandler{
		hub:        config.Hub,
		rooms:      config.Rooms,
		tokenMaker: config.TokenMaker,
		upgrader:   websocket.Upgrader{},
	}, nil
}

func (h *wsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.authenticate(w, r)
	if !ok {
		return
	}
	rooms, err := h.rooms.ListRooms(r.Context(), claims.WorkspaceID, claims.UserID)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	subscription := h.hub.Subscribe(roomIDs(rooms))
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		subscription.Close()
		return
	}
	defer func() { _ = conn.Close() }()
	defer subscription.Close()
	h.streamEvents(r.Context(), conn, subscription)
}

func (h *wsHandler) authenticate(w http.ResponseWriter, r *http.Request) (rpcauth.Claims, bool) {
	claims, err := rpcauth.Authenticate(wsAuthHeader(r), h.tokenMaker)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return rpcauth.Claims{}, false
	}
	return claims, true
}

func (h *wsHandler) streamEvents(ctx context.Context, conn *websocket.Conn, subscription *Subscription) {
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		for {
			if _, _, err := conn.NextReader(); err != nil {
				return
			}
		}
	}()
	for {
		select {
		case event, ok := <-subscription.Events():
			if !ok {
				return
			}
			if err := writeEvent(conn, event, time.Now); err != nil {
				return
			}
		case <-closed:
			return
		case <-ctx.Done():
			return
		}
	}
}

func writeEvent(writer eventWriter, event MessageCreatedEvent, now func() time.Time) error {
	if err := writer.SetWriteDeadline(now().Add(wsWriteTimeout)); err != nil {
		return err
	}
	return writer.WriteJSON(event)
}

func wsAuthHeader(r *http.Request) http.Header {
	header := http.Header{}
	if value := strings.TrimSpace(r.Header.Get("Authorization")); value != "" {
		header.Set("Authorization", value)
		return header
	}
	if token := strings.TrimSpace(r.URL.Query().Get("access_token")); token != "" {
		header.Set("Authorization", "Bearer "+token)
	}
	return header
}

func roomIDs(rooms []roompkg.Room) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(rooms))
	for _, room := range rooms {
		ids = append(ids, room.ID)
	}
	return ids
}
