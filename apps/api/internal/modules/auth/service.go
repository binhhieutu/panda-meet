package auth

import (
	"context"
	"errors"
	"time"

	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

// ServiceConfig contains dependencies and token lifetimes for Service.
type ServiceConfig struct {
	Users             UserRepository
	Tokens            RefreshTokenRepository
	TokenMaker        *platformauth.TokenMaker
	AccessTTL         time.Duration
	RefreshTTL        time.Duration
	Now               func() time.Time
	LoginBackpressure LoginBackpressureConfig
}

// Service coordinates login, refresh-token rotation, logout, and current-user lookup.
type Service struct {
	users      UserRepository
	tokens     RefreshTokenRepository
	tokenMaker *platformauth.TokenMaker
	accessTTL  time.Duration
	refreshTTL time.Duration
	now        func() time.Time
	loginGate  *loginGate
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
		loginGate:  newLoginGate(config.LoginBackpressure),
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
	release, err := s.loginGate.acquire(ctx)
	if err != nil {
		return Session{}, err
	}
	defer release()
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
	if !user.Active {
		return Session{}, ErrInvalidRefreshToken
	}

	session, replacement, err := s.newSessionCandidate(user)
	if err != nil {
		return Session{}, err
	}
	revokedAt := s.now().UTC()
	if _, err := s.tokens.RotateRefreshToken(ctx, token.ID, replacement, revokedAt); err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) {
			return Session{}, ErrInvalidRefreshToken
		}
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
	if !user.Active {
		return User{}, ErrUnauthorized
	}
	return user, nil
}

// issueSession creates a client session and discards the persisted refresh-token record.
func (s *Service) issueSession(ctx context.Context, user User) (Session, error) {
	session, token, err := s.newSessionCandidate(user)
	if err != nil {
		return Session{}, err
	}
	if _, err := s.tokens.CreateRefreshToken(ctx, token); err != nil {
		return Session{}, err
	}
	return session, nil
}

// newSessionCandidate creates client tokens and replacement persistence data without storing it.
func (s *Service) newSessionCandidate(user User) (Session, RefreshTokenCreate, error) {
	accessToken, err := s.tokenMaker.IssueAccessToken(platformauth.TokenSubject{
		UserID:      user.ID.String(),
		WorkspaceID: user.WorkspaceID.String(),
		Email:       user.Email,
	}, s.accessTTL)
	if err != nil {
		return Session{}, RefreshTokenCreate{}, err
	}
	rawRefreshToken, err := generateRefreshToken()
	if err != nil {
		return Session{}, RefreshTokenCreate{}, err
	}
	return Session{
			AccessToken:  accessToken,
			RefreshToken: rawRefreshToken,
			User:         user,
		}, RefreshTokenCreate{
			UserID:    user.ID,
			TokenHash: hashRefreshToken(rawRefreshToken),
			ExpiresAt: s.now().UTC().Add(s.refreshTTL),
		}, nil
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
