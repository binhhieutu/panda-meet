package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
	authmodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/auth"
	callmodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/call"
	membermodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/member"
	roommodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/database"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/livekit"
)

const (
	defaultAccessTokenTTL  = 15 * time.Minute
	defaultRefreshTokenTTL = 14 * 24 * time.Hour
)

type authEntClient = *ent.Client

type appDatabase interface {
	authClient() authEntClient
	Close() error
}

type runtimeDeps struct {
	openDatabase        func(context.Context, database.Config) (appDatabase, error)
	newAuthHandler      func(*authmodule.Service, *platformauth.TokenMaker) (http.Handler, error)
	newAuthRPCHandler   func(*authmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)
	newMemberRPCHandler func(*membermodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)
	newRoomRPCHandler   func(*roommodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)
	newCallRPCHandler   func(*callmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)
}

type entDatabase struct {
	handle *database.Handle
}

// composeApp builds runtime dependencies, the API router, and a cleanup function.
func composeApp(ctx context.Context, cfg config.Config, logger *slog.Logger, deps runtimeDeps) (http.Handler, func() error, error) {
	if deps.openDatabase == nil {
		deps.openDatabase = openEntDatabase
	}
	if deps.newAuthHandler == nil {
		deps.newAuthHandler = newAuthHTTPHandler
	}
	if deps.newAuthRPCHandler == nil {
		deps.newAuthRPCHandler = newAuthRPCHandler
	}
	if deps.newMemberRPCHandler == nil {
		deps.newMemberRPCHandler = newMemberRPCHandler
	}
	if deps.newRoomRPCHandler == nil {
		deps.newRoomRPCHandler = newRoomRPCHandler
	}
	if deps.newCallRPCHandler == nil {
		deps.newCallRPCHandler = newCallRPCHandler
	}

	tokenMaker, err := platformauth.NewTokenMaker(cfg.JWTSecret, "panda-meet-api")
	if err != nil {
		return nil, nil, fmt.Errorf("create token maker: %w", err)
	}

	db, err := deps.openDatabase(ctx, database.Config{URL: cfg.DatabaseURL})
	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}

	authClient := db.authClient()
	if authClient == nil {
		closeErr := db.Close()
		return nil, nil, errors.Join(errors.New("auth ent client is nil"), closeErr)
	}

	liveKitTokenIssuer, err := livekit.NewTokenIssuer(livekit.Config{
		URL:       cfg.LiveKitURL,
		APIKey:    cfg.LiveKitAPIKey,
		APISecret: cfg.LiveKitAPISecret,
		TokenTTL:  time.Duration(cfg.LiveKitTokenTTLSeconds) * time.Second,
	}, nil)
	if err != nil {
		closeErr := db.Close()
		return nil, nil, errors.Join(fmt.Errorf("create livekit token issuer: %w", err), closeErr)
	}

	authRepository := authmodule.NewEntRepository(authClient)
	authService := authmodule.NewService(authmodule.ServiceConfig{
		Users:      authRepository,
		Tokens:     authRepository,
		TokenMaker: tokenMaker,
		AccessTTL:  defaultAccessTokenTTL,
		RefreshTTL: defaultRefreshTokenTTL,
	})
	authHandler, err := deps.newAuthHandler(authService, tokenMaker)
	if err != nil {
		closeErr := db.Close()
		return nil, nil, errors.Join(fmt.Errorf("create auth handler: %w", err), closeErr)
	}
	authRPCPath, authRPCHandler, err := deps.newAuthRPCHandler(authService, tokenMaker)
	if err != nil {
		closeErr := db.Close()
		return nil, nil, errors.Join(fmt.Errorf("create auth rpc handler: %w", err), closeErr)
	}
	memberService := membermodule.NewService(membermodule.NewEntRepository(authClient))
	memberRPCPath, memberRPCHandler, err := deps.newMemberRPCHandler(memberService, tokenMaker)
	if err != nil {
		closeErr := db.Close()
		return nil, nil, errors.Join(fmt.Errorf("create member rpc handler: %w", err), closeErr)
	}
	roomRepository := roommodule.NewEntRepository(authClient)
	roomService := roommodule.NewService(roomRepository)
	roomRPCPath, roomRPCHandler, err := deps.newRoomRPCHandler(roomService, tokenMaker)
	if err != nil {
		closeErr := db.Close()
		return nil, nil, errors.Join(fmt.Errorf("create room rpc handler: %w", err), closeErr)
	}
	callService, err := callmodule.NewService(callmodule.ServiceConfig{
		Rooms:  roomRepository,
		Calls:  callmodule.NewEntRepository(authClient),
		Tokens: liveKitTokenIssuer,
	})
	if err != nil {
		closeErr := db.Close()
		return nil, nil, errors.Join(fmt.Errorf("create call service: %w", err), closeErr)
	}
	callRPCPath, callRPCHandler, err := deps.newCallRPCHandler(callService, tokenMaker)
	if err != nil {
		closeErr := db.Close()
		return nil, nil, errors.Join(fmt.Errorf("create call rpc handler: %w", err), closeErr)
	}

	cleanup := func() error {
		return db.Close()
	}
	return NewRouter(
		cfg,
		logger,
		WithAuthHandler(authHandler),
		WithAuthRPCHandler(authRPCPath, authRPCHandler),
		WithRPCHandler(memberRPCPath, memberRPCHandler),
		WithRPCHandler(roomRPCPath, roomRPCHandler),
		WithRPCHandler(callRPCPath, callRPCHandler),
	), cleanup, nil
}

// openEntDatabase opens the configured Postgres database for Ent-backed modules.
func openEntDatabase(ctx context.Context, cfg database.Config) (appDatabase, error) {
	handle, err := database.Open(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &entDatabase{handle: handle}, nil
}

// authClient returns the Ent client used by auth repositories.
func (d *entDatabase) authClient() authEntClient {
	if d == nil || d.handle == nil {
		return nil
	}
	return d.handle.Client
}

// Close releases the database handle created during app composition.
func (d *entDatabase) Close() error {
	if d == nil || d.handle == nil {
		return nil
	}
	return d.handle.Close()
}

// newAuthHTTPHandler adapts the auth module constructor to the app seam.
func newAuthHTTPHandler(service *authmodule.Service, tokenMaker *platformauth.TokenMaker) (http.Handler, error) {
	return authmodule.NewHandler(service, tokenMaker)
}

// newAuthRPCHandler adapts the auth RPC constructor to the app seam.
func newAuthRPCHandler(service *authmodule.Service, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	return authmodule.NewRPCHandler(service, tokenMaker)
}

// newMemberRPCHandler adapts the member RPC constructor to the app seam.
func newMemberRPCHandler(service *membermodule.Service, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	return membermodule.NewRPCHandler(service, tokenMaker)
}

// newRoomRPCHandler adapts the room RPC constructor to the app seam.
func newRoomRPCHandler(service *roommodule.Service, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	return roommodule.NewRPCHandler(service, tokenMaker)
}

// newCallRPCHandler adapts the call RPC constructor to the app seam.
func newCallRPCHandler(service *callmodule.Service, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	return callmodule.NewRPCHandler(service, tokenMaker)
}
