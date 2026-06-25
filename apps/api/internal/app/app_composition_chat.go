package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
	chatmodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/chat"
	roommodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
)

type chatRPCHandlerFactory func(*chatmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)
type chatWSHandlerFactory func(*chatmodule.Hub, *roommodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)

type chatRuntime struct {
	rpcPath    string
	rpcHandler http.Handler
	wsPath     string
	wsHandler  http.Handler
	cleanup    func() error
}

// newChatRuntime wires chat service, RPC, and realtime websocket dependencies.
func newChatRuntime(
	ctx context.Context,
	cfg config.Config,
	authClient authEntClient,
	roomRepository *roommodule.EntRepository,
	roomService *roommodule.Service,
	tokenMaker *platformauth.TokenMaker,
	deps runtimeDeps,
) (chatRuntime, error) {
	hub := chatmodule.NewHub()
	publisher := chatmodule.NewAsyncMessagePublisher(chatmodule.AsyncMessagePublisherConfig{
		Downstream:     hub,
		Workers:        cfg.ChatEventWorkers,
		QueueSize:      cfg.ChatEventQueueSize,
		PublishTimeout: time.Duration(cfg.ChatEventPublishTimeoutMillis) * time.Millisecond,
	})
	publisher.Start(ctx)
	cleanup := func() error {
		shutdownTimeout := time.Duration(cfg.ChatEventShutdownTimeoutMillis) * time.Millisecond
		if shutdownTimeout <= 0 {
			shutdownTimeout = chatmodule.DefaultChatEventShutdownTimeout
		}
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		return publisher.Shutdown(shutdownCtx)
	}

	service, err := newChatService(
		authClient,
		roomRepository,
		publisher,
		time.Duration(cfg.ChatRoomAccessCacheTTLMillis)*time.Millisecond,
		cfg.ChatSendMaxConcurrent,
	)
	if err != nil {
		return chatRuntime{}, errors.Join(fmt.Errorf("create chat service: %w", err), cleanup())
	}
	rpcPath, rpcHandler, err := deps.newChatRPCHandler(service, tokenMaker)
	if err != nil {
		return chatRuntime{}, errors.Join(fmt.Errorf("create chat rpc handler: %w", err), cleanup())
	}
	wsPath, wsHandler, err := deps.newChatWSHandler(hub, roomService, tokenMaker)
	if err != nil {
		return chatRuntime{}, errors.Join(fmt.Errorf("create chat ws handler: %w", err), cleanup())
	}
	return chatRuntime{
		rpcPath: rpcPath, rpcHandler: rpcHandler,
		wsPath: wsPath, wsHandler: wsHandler,
		cleanup: cleanup,
	}, nil
}

// newChatService wires message storage and room membership lookup.
func newChatService(
	authClient authEntClient,
	roomRepository *roommodule.EntRepository,
	events chatmodule.MessagePublisher,
	roomAccessCacheTTL time.Duration,
	sendMaxConcurrent int,
) (*chatmodule.Service, error) {
	return chatmodule.NewService(chatmodule.ServiceConfig{
		Messages:           chatmodule.NewEntRepository(authClient),
		Rooms:              roomRepository,
		Events:             events,
		RoomAccessCacheTTL: roomAccessCacheTTL,
		SendMaxConcurrent:  sendMaxConcurrent,
	})
}

// newChatRPCHandler adapts the chat RPC constructor to the app seam.
func newChatRPCHandler(service *chatmodule.Service, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	return chatmodule.NewRPCHandler(service, tokenMaker)
}

// newChatWSHandler adapts the chat websocket constructor to the app seam.
func newChatWSHandler(
	hub *chatmodule.Hub,
	rooms *roommodule.Service,
	tokenMaker *platformauth.TokenMaker,
) (string, http.Handler, error) {
	handler, err := chatmodule.NewWSHandler(chatmodule.WSHandlerConfig{
		Hub: hub, Rooms: rooms, TokenMaker: tokenMaker,
	})
	if err != nil {
		return "", nil, err
	}
	return "/ws", handler, nil
}
