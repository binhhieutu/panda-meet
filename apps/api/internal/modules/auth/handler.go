package auth

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"

	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

const maxAuthJSONBodyBytes = 1 << 20

type authService interface {
	Login(ctx context.Context, input LoginInput) (Session, error)
	Refresh(ctx context.Context, refreshToken string) (Session, error)
	Logout(ctx context.Context, refreshToken string) error
	Me(ctx context.Context, userID uuid.UUID) (User, error)
}

// Handler exposes HTTP JSON auth endpoints backed by the auth service.
type Handler struct {
	service    authService
	tokenMaker *platformauth.TokenMaker
	mux        *http.ServeMux
}

// NewHandler builds an auth HTTP handler without composing storage dependencies.
func NewHandler(service authService, tokenMaker *platformauth.TokenMaker) (*Handler, error) {
	if isNilAuthService(service) {
		return nil, errors.New("auth handler service is nil")
	}
	if tokenMaker == nil {
		return nil, errors.New("auth handler token maker is nil")
	}
	handler := &Handler{
		service:    service,
		tokenMaker: tokenMaker,
		mux:        http.NewServeMux(),
	}
	handler.mux.HandleFunc("POST /api/auth/login", handler.login)
	handler.mux.HandleFunc("POST /api/auth/refresh", handler.refresh)
	handler.mux.HandleFunc("POST /api/auth/logout", handler.logout)
	handler.mux.HandleFunc("GET /api/auth/me", handler.me)
	return handler, nil
}

// isNilAuthService detects nil auth service interfaces and typed nil values.
func isNilAuthService(service authService) bool {
	if service == nil {
		return true
	}
	value := reflect.ValueOf(service)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

// ServeHTTP routes auth requests to endpoint handlers.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeMappedError(w, err)
		return
	}
	workspaceID, err := uuid.Parse(req.WorkspaceID)
	if err != nil || strings.TrimSpace(req.Email) == "" || req.Password == "" {
		writeMappedError(w, errBadRequest)
		return
	}
	session, err := h.service.Login(r.Context(), LoginInput{
		WorkspaceID: workspaceID,
		Email:       req.Email,
		Password:    req.Password,
	})
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newSessionResponse(session))
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeMappedError(w, err)
		return
	}
	if strings.TrimSpace(req.RefreshToken) == "" {
		writeMappedError(w, errBadRequest)
		return
	}
	session, err := h.service.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newSessionResponse(session))
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeMappedError(w, err)
		return
	}
	if strings.TrimSpace(req.RefreshToken) == "" {
		writeMappedError(w, errBadRequest)
		return
	}
	if err := h.service.Logout(r.Context(), req.RefreshToken); err != nil {
		writeMappedError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	rawToken, ok := bearerToken(r.Header.Get("Authorization"))
	if !ok {
		writeMappedError(w, ErrUnauthorized)
		return
	}
	claims, err := h.tokenMaker.VerifyAccessToken(rawToken)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		writeMappedError(w, ErrUnauthorized)
		return
	}
	user, err := h.service.Me(r.Context(), userID)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newUserResponse(user))
}

func bearerToken(header string) (string, bool) {
	scheme, token, ok := strings.Cut(strings.TrimSpace(header), " ")
	return token, ok && strings.EqualFold(scheme, "Bearer") && token != ""
}
