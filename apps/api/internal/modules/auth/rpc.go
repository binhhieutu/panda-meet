package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

type rpcHandler struct {
	service    authService
	tokenMaker *platformauth.TokenMaker
}

// NewRPCHandler builds the ConnectRPC AuthService handler and route pattern.
func NewRPCHandler(service authService, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	if isNilAuthService(service) {
		return "", nil, errors.New("auth rpc service is nil")
	}
	if tokenMaker == nil {
		return "", nil, errors.New("auth rpc token maker is nil")
	}
	path, handler := meetv1connect.NewAuthServiceHandler(&rpcHandler{
		service:    service,
		tokenMaker: tokenMaker,
	})
	return path, handler, nil
}

func (h *rpcHandler) Login(ctx context.Context, req *connect.Request[meetv1.LoginRequest]) (*connect.Response[meetv1.LoginResponse], error) {
	workspaceID, err := uuid.Parse(req.Msg.WorkspaceId)
	if err != nil || strings.TrimSpace(req.Msg.Email) == "" || req.Msg.Password == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errBadRequest)
	}
	session, err := h.service.Login(ctx, LoginInput{
		WorkspaceID: workspaceID,
		Email:       req.Msg.Email,
		Password:    req.Msg.Password,
	})
	if err != nil {
		return nil, mapRPCError(err)
	}
	return connect.NewResponse(&meetv1.LoginResponse{Session: newRPCSession(session)}), nil
}

func (h *rpcHandler) RefreshToken(ctx context.Context, req *connect.Request[meetv1.RefreshTokenRequest]) (*connect.Response[meetv1.RefreshTokenResponse], error) {
	if strings.TrimSpace(req.Msg.RefreshToken) == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errBadRequest)
	}
	session, err := h.service.Refresh(ctx, req.Msg.RefreshToken)
	if err != nil {
		return nil, mapRPCError(err)
	}
	return connect.NewResponse(&meetv1.RefreshTokenResponse{Session: newRPCSession(session)}), nil
}

func (h *rpcHandler) Logout(ctx context.Context, req *connect.Request[meetv1.LogoutRequest]) (*connect.Response[meetv1.LogoutResponse], error) {
	if strings.TrimSpace(req.Msg.RefreshToken) == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errBadRequest)
	}
	if err := h.service.Logout(ctx, req.Msg.RefreshToken); err != nil {
		return nil, mapRPCError(err)
	}
	return connect.NewResponse(&meetv1.LogoutResponse{}), nil
}

func (h *rpcHandler) Me(ctx context.Context, req *connect.Request[meetv1.MeRequest]) (*connect.Response[meetv1.MeResponse], error) {
	rawToken, ok := bearerToken(req.Header().Get("Authorization"))
	if !ok {
		return nil, mapRPCError(ErrUnauthorized)
	}
	claims, err := h.tokenMaker.VerifyAccessToken(rawToken)
	if err != nil {
		return nil, mapRPCError(ErrUnauthorized)
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, mapRPCError(ErrUnauthorized)
	}
	user, err := h.service.Me(ctx, userID)
	if err != nil {
		return nil, mapRPCError(err)
	}
	return connect.NewResponse(&meetv1.MeResponse{User: newRPCUser(user)}), nil
}

func newRPCSession(session Session) *meetv1.Session {
	return &meetv1.Session{
		AccessToken:  session.AccessToken,
		RefreshToken: session.RefreshToken,
		User:         newRPCUser(session.User),
	}
}

func newRPCUser(user User) *meetv1.User {
	return &meetv1.User{
		Id:          user.ID.String(),
		WorkspaceId: user.WorkspaceID.String(),
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Role:        user.Role,
		Active:      user.Active,
	}
}

func mapRPCError(err error) error {
	switch {
	case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrInvalidRefreshToken), errors.Is(err, ErrUnauthorized), errors.Is(err, platformauth.ErrInvalidToken):
		return connect.NewError(connect.CodeUnauthenticated, err)
	case errors.Is(err, ErrUserNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, errBadRequest):
		return connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return connect.NewError(connect.CodeInternal, errors.New("internal error"))
	}
}
