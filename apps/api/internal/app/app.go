package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/internal/config"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/httpx"
)

type routerDeps struct {
	authHandler http.Handler
	rpcHandlers []rpcHandlerMount
	wsHandler   rpcHandlerMount
	dbStats     func() sql.DBStats
}

type rpcHandlerMount struct {
	path    string
	handler http.Handler
}

// RouterOption configures optional route dependencies for NewRouter.
type RouterOption func(*routerDeps)

// WithAuthHandler mounts the auth handler without constructing runtime storage dependencies.
func WithAuthHandler(handler http.Handler) RouterOption {
	return func(deps *routerDeps) {
		deps.authHandler = handler
	}
}

// WithAuthRPCHandler mounts the generated AuthService RPC handler at its route path.
func WithAuthRPCHandler(path string, handler http.Handler) RouterOption {
	return WithRPCHandler(path, handler)
}

// WithRPCHandler mounts a generated ConnectRPC handler at its route path.
func WithRPCHandler(path string, handler http.Handler) RouterOption {
	return func(deps *routerDeps) {
		deps.rpcHandlers = append(deps.rpcHandlers, rpcHandlerMount{
			path:    path,
			handler: handler,
		})
	}
}

// WithWSHandler mounts the chat realtime websocket handler at /ws.
func WithWSHandler(handler http.Handler) RouterOption {
	return withWSHandler("/ws", handler)
}

// WithDBStats mounts local database pool stats when APP_ENV is local.
func WithDBStats(stats func() sql.DBStats) RouterOption {
	return func(deps *routerDeps) {
		deps.dbStats = stats
	}
}

func withWSHandler(path string, handler http.Handler) RouterOption {
	return func(deps *routerDeps) {
		deps.wsHandler = rpcHandlerMount{path: path, handler: handler}
	}
}

// NewRouter builds the API router and shared middleware chain.
func NewRouter(cfg config.Config, logger *slog.Logger, options ...RouterOption) http.Handler {
	var deps routerDeps
	for _, option := range options {
		option(&deps)
	}

	mux := http.NewServeMux()
	if deps.authHandler != nil {
		mux.Handle("/api/auth/", deps.authHandler)
	}
	for _, mount := range deps.rpcHandlers {
		if mount.path != "" && mount.handler != nil {
			mux.Handle(mount.path, mount.handler)
		}
	}
	if deps.wsHandler.path != "" && deps.wsHandler.handler != nil {
		mux.Handle("GET "+deps.wsHandler.path, deps.wsHandler.handler)
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ready\n"))
	})
	if cfg.Env == "local" && deps.dbStats != nil {
		mux.HandleFunc("GET /debug/dbstats", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(deps.dbStats()); err != nil {
				http.Error(w, "encode db stats", http.StatusInternalServerError)
			}
		})
	}
	return httpx.RequestIDMiddleware(logRequests(logger, mux))
}

func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) (err error) {
	handler, cleanup, err := composeApp(ctx, cfg, logger, runtimeDeps{})
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := cleanup(); closeErr != nil {
			logger.Error("close api resources", slog.String("error", closeErr.Error()))
			err = errors.Join(err, fmt.Errorf("close api resources: %w", closeErr))
		}
	}()

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		logger.Info("api listening", slog.String("addr", cfg.HTTPAddr), slog.String("env", cfg.Env))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errc <- err
			return
		}
		errc <- nil
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown api server: %w", err)
		}
		return nil
	}
}

func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("http request",
			slog.String("request_id", httpx.RequestIDFromContext(r.Context())),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Duration("duration", time.Since(started)),
		)
	})
}
