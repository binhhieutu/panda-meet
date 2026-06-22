package rpcauth

import (
	"errors"
	"net/http"
	"strings"

	"connectrpc.com/connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

var errUnauthorized = errors.New("unauthorized")

// Claims contains authenticated RPC caller identity from the access token.
type Claims struct {
	UserID      uuid.UUID
	WorkspaceID uuid.UUID
	Email       string
}

// Authenticate verifies a ConnectRPC bearer token and returns parsed caller claims.
func Authenticate(headers http.Header, tokenMaker *platformauth.TokenMaker) (Claims, error) {
	if tokenMaker == nil {
		return Claims{}, unauthenticated(errUnauthorized)
	}
	rawToken, ok := bearerToken(headers.Get("Authorization"))
	if !ok {
		return Claims{}, unauthenticated(errUnauthorized)
	}
	claims, err := tokenMaker.VerifyAccessToken(rawToken)
	if err != nil {
		return Claims{}, unauthenticated(platformauth.ErrInvalidToken)
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return Claims{}, unauthenticated(errUnauthorized)
	}
	workspaceID, err := uuid.Parse(claims.WorkspaceID)
	if err != nil {
		return Claims{}, unauthenticated(errUnauthorized)
	}
	return Claims{
		UserID:      userID,
		WorkspaceID: workspaceID,
		Email:       claims.Email,
	}, nil
}

func bearerToken(header string) (string, bool) {
	scheme, token, ok := strings.Cut(strings.TrimSpace(header), " ")
	return token, ok && strings.EqualFold(scheme, "Bearer") && token != ""
}

func unauthenticated(err error) error {
	return connect.NewError(connect.CodeUnauthenticated, err)
}
