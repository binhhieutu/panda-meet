// Package auth contains application auth use cases and repository contracts.
package auth

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrInvalidCredentials is returned when login credentials do not match a user.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidRefreshToken is returned when a refresh token cannot be used.
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	// ErrLoginOverloaded is returned when password login is temporarily saturated.
	ErrLoginOverloaded = errors.New("login temporarily overloaded")
	// ErrUnauthorized is returned when a request lacks valid auth state.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrUserNotFound is returned when a current-user lookup cannot find the user.
	ErrUserNotFound = errors.New("user not found")
)

// User is the auth module projection needed for credential checks and identity responses.
type User struct {
	ID           uuid.UUID
	WorkspaceID  uuid.UUID
	Email        string
	DisplayName  string
	PasswordHash string
	Role         string
	Active       bool
}

// RefreshToken is the persisted refresh-token projection used by the auth service.
type RefreshToken struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	TokenHash         string
	ExpiresAt         time.Time
	RevokedAt         *time.Time
	ReplacedByTokenID *uuid.UUID
}

// RefreshTokenCreate carries the values required to persist a new refresh token.
type RefreshTokenCreate struct {
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
}

// LoginInput contains the workspace-scoped credentials for login.
type LoginInput struct {
	WorkspaceID uuid.UUID
	Email       string
	Password    string
}

// Session contains the access token and opaque refresh token returned to clients.
type Session struct {
	AccessToken  string
	RefreshToken string
	User         User
}
