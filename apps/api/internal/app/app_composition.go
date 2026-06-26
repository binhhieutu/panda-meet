package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
	authmodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/auth"
	membermodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/member"
	roommodule "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/database"
)

const (
	defaultAccessTokenTTL  = 15 * time.Minute
	defaultRefreshTokenTTL = 14 * 24 * time.Hour
)

type authEntClient = *ent.Client

type appDatabase interface {
	authClient() authEntClient
	Stats() sql.DBStats
	Close() error
}

type runtimeDeps struct {
	openDatabase           func(context.Context, database.Config) (appDatabase, error)
	newAuthHandler         func(*authmodule.Service, *platformauth.TokenMaker) (http.Handler, error)
	newAuthRPCHandler      func(*authmodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)
	newMemberRPCHandler    func(*membermodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)
	newRoomRPCHandler      func(*roommodule.Service, *platformauth.TokenMaker) (string, http.Handler, error)
	newChatRPCHandler      chatRPCHandlerFactory
	newChatWSHandler       chatWSHandlerFactory
	newCallRPCHandler      callRPCHandlerFactory
	newRecordingRPCHandler recordingRPCHandlerFactory
}

type entDatabase struct {
	handle *database.Handle
}

// composeApp builds runtime dependencies, the API router, and a cleanup function.
func composeApp(ctx context.Context, cfg config.Config, logger *slog.Logger, deps runtimeDeps) (http.Handler, func() error, error) {
	deps = defaultRuntimeDeps(deps)

	tokenMaker, err := platformauth.NewTokenMaker(cfg.JWTSecret, "panda-meet-api")
	if err != nil {
		return nil, nil, fmt.Errorf("create token maker: %w", err)
	}

	dbConfig := database.Config{
		URL:             cfg.DatabaseURL,
		MaxOpenConns:    cfg.DBMaxOpenConns,
		MaxIdleConns:    cfg.DBMaxIdleConns,
		ConnMaxLifetime: time.Duration(cfg.DBConnMaxLifetimeSeconds) * time.Second,
		ConnMaxIdleTime: time.Duration(cfg.DBConnMaxIdleTimeSeconds) * time.Second,
	}
	db, err := deps.openDatabase(ctx, dbConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}
	logger.Info("database pool configured",
		slog.Int("max_open_conns", dbConfig.MaxOpenConns),
		slog.Int("max_idle_conns", dbConfig.MaxIdleConns),
		slog.Duration("conn_max_lifetime", dbConfig.ConnMaxLifetime),
		slog.Duration("conn_max_idle_time", dbConfig.ConnMaxIdleTime),
	)

	authClient := db.authClient()
	if authClient == nil {
		closeErr := db.Close()
		return nil, nil, errors.Join(errors.New("auth ent client is nil"), closeErr)
	}

	liveKitTokenIssuer, err := newLiveKitTokenIssuer(cfg)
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
		LoginBackpressure: authmodule.LoginBackpressureConfig{
			MaxConcurrent: cfg.AuthLoginMaxConcurrent,
			QueueLimit:    cfg.AuthLoginQueueLimit,
			QueueTimeout:  time.Duration(cfg.AuthLoginQueueTimeoutMillis) * time.Millisecond,
		},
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
	chat, err := newChatRuntime(ctx, cfg, authClient, roomRepository, roomService, tokenMaker, deps)
	if err != nil {
		closeErr := db.Close()
		return nil, nil, errors.Join(err, closeErr)
	}
	callService, err := newCallService(authClient, roomRepository, liveKitTokenIssuer)
	if err != nil {
		closeErr := errors.Join(chat.cleanup(), db.Close())
		return nil, nil, errors.Join(fmt.Errorf("create call service: %w", err), closeErr)
	}
	callRPCPath, callRPCHandler, err := deps.newCallRPCHandler(callService, tokenMaker)
	if err != nil {
		closeErr := errors.Join(chat.cleanup(), db.Close())
		return nil, nil, errors.Join(fmt.Errorf("create call rpc handler: %w", err), closeErr)
	}
	recordingRPCPath, recordingRPCHandler, err := newRecordingRuntime(cfg, authClient, tokenMaker, deps.newRecordingRPCHandler)
	if err != nil {
		closeErr := errors.Join(chat.cleanup(), db.Close())
		return nil, nil, errors.Join(err, closeErr)
	}

	cleanup := func() error {
		var chatErr error
		if chat.cleanup != nil {
			chatErr = chat.cleanup()
		}
		return errors.Join(chatErr, db.Close())
	}
	routerOptions := []RouterOption{
		WithAuthHandler(authHandler),
		WithAuthRPCHandler(authRPCPath, authRPCHandler),
		WithRPCHandler(memberRPCPath, memberRPCHandler),
		WithRPCHandler(roomRPCPath, roomRPCHandler),
		WithRPCHandler(chat.rpcPath, chat.rpcHandler),
		withWSHandler(chat.wsPath, chat.wsHandler),
		WithRPCHandler(callRPCPath, callRPCHandler),
		WithRPCHandler(recordingRPCPath, recordingRPCHandler),
	}
	if cfg.Env == "local" {
		routerOptions = append(routerOptions, WithDBStats(db.Stats))
	}
	return NewRouter(cfg, logger, routerOptions...), cleanup, nil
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

func (d *entDatabase) Stats() sql.DBStats {
	if d == nil || d.handle == nil {
		return sql.DBStats{}
	}
	return d.handle.Stats()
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
