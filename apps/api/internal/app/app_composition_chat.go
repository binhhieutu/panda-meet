package app

import (
	"fmt"
	"net/http"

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
}

// newChatRuntime wires chat service, RPC, and realtime websocket dependencies.
func newChatRuntime(
	authClient authEntClient,
	roomRepository *roommodule.EntRepository,
	roomService *roommodule.Service,
	tokenMaker *platformauth.TokenMaker,
	deps runtimeDeps,
) (chatRuntime, error) {
	hub := chatmodule.NewHub()
	service, err := newChatService(authClient, roomRepository, hub)
	if err != nil {
		return chatRuntime{}, fmt.Errorf("create chat service: %w", err)
	}
	rpcPath, rpcHandler, err := deps.newChatRPCHandler(service, tokenMaker)
	if err != nil {
		return chatRuntime{}, fmt.Errorf("create chat rpc handler: %w", err)
	}
	wsPath, wsHandler, err := deps.newChatWSHandler(hub, roomService, tokenMaker)
	if err != nil {
		return chatRuntime{}, fmt.Errorf("create chat ws handler: %w", err)
	}
	return chatRuntime{
		rpcPath: rpcPath, rpcHandler: rpcHandler,
		wsPath: wsPath, wsHandler: wsHandler,
	}, nil
}

// newChatService wires message storage and room membership lookup.
func newChatService(
	authClient authEntClient,
	roomRepository *roommodule.EntRepository,
	events chatmodule.MessagePublisher,
) (*chatmodule.Service, error) {
	return chatmodule.NewService(chatmodule.ServiceConfig{
		Messages: chatmodule.NewEntRepository(authClient),
		Rooms:    roomRepository,
		Events:   events,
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
