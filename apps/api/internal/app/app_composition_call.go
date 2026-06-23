package app

import (
	"net/http"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
	callmodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/call"
	roommodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/livekit"
)

type callRPCHandlerFactory func(*callmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)

// newLiveKitTokenIssuer creates the runtime issuer used by call control.
func newLiveKitTokenIssuer(cfg config.Config) (*livekit.TokenIssuer, error) {
	return livekit.NewTokenIssuer(livekit.Config{
		URL:       cfg.LiveKitURL,
		APIKey:    cfg.LiveKitAPIKey,
		APISecret: cfg.LiveKitAPISecret,
		TokenTTL:  time.Duration(cfg.LiveKitTokenTTLSeconds) * time.Second,
	}, nil)
}

// newCallService wires call storage, room lookup, and LiveKit token issuance.
func newCallService(authClient authEntClient, roomRepository *roommodule.EntRepository, tokenIssuer *livekit.TokenIssuer) (*callmodule.Service, error) {
	return callmodule.NewService(callmodule.ServiceConfig{
		Rooms:  roomRepository,
		Calls:  callmodule.NewEntRepository(authClient),
		Tokens: tokenIssuer,
	})
}

// newCallRPCHandler adapts the call RPC constructor to the app seam.
func newCallRPCHandler(service *callmodule.Service, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	return callmodule.NewRPCHandler(service, tokenMaker)
}
