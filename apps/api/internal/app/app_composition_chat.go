package app

import (
	"net/http"

	chatmodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/chat"
	roommodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
)

type chatRPCHandlerFactory func(*chatmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)

// newChatService wires message storage and room membership lookup.
func newChatService(authClient authEntClient, roomRepository *roommodule.EntRepository) (*chatmodule.Service, error) {
	return chatmodule.NewService(chatmodule.ServiceConfig{
		Messages: chatmodule.NewEntRepository(authClient),
		Rooms:    roomRepository,
	})
}

// newChatRPCHandler adapts the chat RPC constructor to the app seam.
func newChatRPCHandler(service *chatmodule.Service, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	return chatmodule.NewRPCHandler(service, tokenMaker)
}
