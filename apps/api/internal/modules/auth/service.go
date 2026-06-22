package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

const refreshTokenBytes = 32

// ServiceConfig contains dependencies and token lifetimes for Service.
type ServiceConfig struct {
	Users      UserRepository
	Tokens     RefreshTokenRepository
	TokenMaker *platformauth.TokenMaker
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	Now        func() time.Time
}

// Service coordinates login, refresh-token rotation, logout, and current-user lookup.
type Service struct {
	users      UserRepository
	tokens     RefreshTokenRepository
	tokenMaker *platformauth.TokenMaker
	accessTTL  time.Duration
	refreshTTL time.Duration
	now        func() time.Time
}

// NewService builds an auth service from repository and token dependencies.
func NewService(config ServiceConfig) *Service {
	now := config.Now
	if now == nil {
		now = time.Now
	}
	return &Service{
		users:      config.Users,
		tokens:     config.Tokens,
		tokenMaker: config.TokenMaker,
		accessTTL:  config.AccessTTL,
		refreshTTL: config.RefreshTTL,
		now:        now,
	}
}

// Login verifies credentials and returns a JWT access token plus an opaque refresh token.
func (s *Service) Login(ctx context.Context, input LoginInput) (Session, error) {
	user, err := s.users.FindUserByWorkspaceEmail(ctx, input.WorkspaceID, input.Email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return Session{}, ErrInvalidCredentials
		}
		return Session{}, err
	}
	if !user.Active {
		return Session{}, ErrInvalidCredentials
	}
	if err := platformauth.VerifyPassword(user.PasswordHash, input.Password); err != nil {
		return Session{}, ErrInvalidCredentials
	}
	return s.issueSession(ctx, user)
}

// Refresh rotates a valid refresh token and returns a new access/refresh-token pair.
func (s *Service) Refresh(ctx context.Context, rawRefreshToken string) (Session, error) {
	token, err := s.validRefreshToken(ctx, rawRefreshToken)
	if err != nil {
		return Session{}, err
	}
	user, err := s.users.FindUserByID(ctx, token.UserID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return Session{}, ErrInvalidRefreshToken
		}
		return Session{}, err
	}

	session, replacement, err := s.issueSessionWithRecord(ctx, user)
	if err != nil {
		return Session{}, err
	}
	revokedAt := s.now().UTC()
	if err := s.tokens.RevokeRefreshToken(ctx, token.ID, revokedAt, &replacement.ID); err != nil {
		return Session{}, err
	}
	return session, nil
}

// Logout revokes a refresh token so it cannot be used again.
func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	token, err := s.validRefreshToken(ctx, rawRefreshToken)
	if err != nil {
		return err
	}
	return s.tokens.RevokeRefreshToken(ctx, token.ID, s.now().UTC(), nil)
}

// Me returns the current authenticated user's auth projection.
func (s *Service) Me(ctx context.Context, userID uuid.UUID) (User, error) {
	user, err := s.users.FindUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return user, nil
}

// issueSession creates a client session and discards the persisted refresh-token record.
func (s *Service) issueSession(ctx context.Context, user User) (Session, error) {
	session, _, err := s.issueSessionWithRecord(ctx, user)
	return session, err
}

// issueSessionWithRecord creates access-token and refresh-token values for a user.
func (s *Service) issueSessionWithRecord(ctx context.Context, user User) (Session, RefreshToken, error) {
	accessToken, err := s.tokenMaker.IssueAccessToken(platformauth.TokenSubject{
		UserID:      user.ID.String(),
		WorkspaceID: user.WorkspaceID.String(),
		Email:       user.Email,
	}, s.accessTTL)
	if err != nil {
		return Session{}, RefreshToken{}, err
	}
	rawRefreshToken, err := generateRefreshToken()
	if err != nil {
		return Session{}, RefreshToken{}, err
	}
	refreshToken, err := s.tokens.CreateRefreshToken(ctx, RefreshTokenCreate{
		UserID:    user.ID,
		TokenHash: hashRefreshToken(rawRefreshToken),
		ExpiresAt: s.now().UTC().Add(s.refreshTTL),
	})
	if err != nil {
		return Session{}, RefreshToken{}, err
	}
	return Session{
		AccessToken:  accessToken,
		RefreshToken: rawRefreshToken,
		User:         user,
	}, refreshToken, nil
}

// validRefreshToken returns a persisted token only when it exists and is active.
func (s *Service) validRefreshToken(ctx context.Context, rawRefreshToken string) (RefreshToken, error) {
	if rawRefreshToken == "" {
		return RefreshToken{}, ErrInvalidRefreshToken
	}
	token, err := s.tokens.FindRefreshTokenByHash(ctx, hashRefreshToken(rawRefreshToken))
	if err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) {
			return RefreshToken{}, ErrInvalidRefreshToken
		}
		return RefreshToken{}, err
	}
	if token.RevokedAt != nil || !token.ExpiresAt.After(s.now().UTC()) {
		return RefreshToken{}, ErrInvalidRefreshToken
	}
	return token, nil
}

// generateRefreshToken creates a random URL-safe opaque refresh token.
func generateRefreshToken() (string, error) {
	token := make([]byte, refreshTokenBytes)
	if _, err := rand.Read(token); err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(token), nil
}

// hashRefreshToken returns the deterministic storage hash for a raw refresh token.
func hashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
