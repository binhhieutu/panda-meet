package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// UserRepository defines workspace-scoped and current-user lookup operations.
type UserRepository interface {
	FindUserByWorkspaceEmail(ctx context.Context, workspaceID uuid.UUID, email string) (User, error)
	FindUserByID(ctx context.Context, userID uuid.UUID) (User, error)
}

// RefreshTokenRepository defines persistence operations for opaque refresh-token sessions.
type RefreshTokenRepository interface {
	CreateRefreshToken(ctx context.Context, token RefreshTokenCreate) (RefreshToken, error)
	FindRefreshTokenByHash(ctx context.Context, tokenHash string) (RefreshToken, error)
	RotateRefreshToken(ctx context.Context, currentTokenID uuid.UUID, replacement RefreshTokenCreate, revokedAt time.Time) (RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, id uuid.UUID, revokedAt time.Time, replacedByTokenID *uuid.UUID) error
}
