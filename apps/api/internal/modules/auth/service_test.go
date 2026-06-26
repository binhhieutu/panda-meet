package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestServiceLoginReturnsTokensForValidCredentials(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 6, 22, 12, 0, 0, 0, time.UTC)
	store := newFakeStore(t)
	user := store.addUser(t, "alice@panda.test", "PandaMeet123!")
	service := newTestService(t, store, now)

	session, err := service.Login(ctx, LoginInput{
		WorkspaceID: user.WorkspaceID,
		Email:       user.Email,
		Password:    "PandaMeet123!",
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	assertTokenSubject(t, service, session.AccessToken, user)
	if session.RefreshToken == "" {
		t.Fatal("Login() refresh token is empty")
	}
	if len(store.tokens) != 1 {
		t.Fatalf("stored refresh token count = %d, want 1", len(store.tokens))
	}
	stored := store.onlyToken(t)
	if stored.TokenHash == "" {
		t.Fatal("stored refresh token hash is empty")
	}
	if stored.TokenHash == session.RefreshToken {
		t.Fatal("stored refresh token must not equal raw refresh token")
	}
	if stored.UserID != user.ID {
		t.Fatalf("stored user id = %s, want %s", stored.UserID, user.ID)
	}
	if !stored.ExpiresAt.Equal(now.Add(testRefreshTTL)) {
		t.Fatalf("stored expires at = %s, want %s", stored.ExpiresAt, now.Add(testRefreshTTL))
	}
}

func TestServiceLoginRejectsInvalidPassword(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore(t)
	user := store.addUser(t, "alice@panda.test", "PandaMeet123!")
	service := newTestService(t, store, time.Now())

	_, err := service.Login(ctx, LoginInput{
		WorkspaceID: user.WorkspaceID,
		Email:       user.Email,
		Password:    "WrongPassword123!",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want %v", err, ErrInvalidCredentials)
	}
	if len(store.tokens) != 0 {
		t.Fatalf("stored refresh token count = %d, want 0", len(store.tokens))
	}
}

func TestServiceLoginRejectsMissingUser(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore(t)
	service := newTestService(t, store, time.Now())

	_, err := service.Login(ctx, LoginInput{
		WorkspaceID: uuid.New(),
		Email:       "missing@panda.test",
		Password:    "PandaMeet123!",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want %v", err, ErrInvalidCredentials)
	}
}

func TestServiceLoginReturnsOverloadedWhenPasswordGateIsFull(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore(t)
	user := store.addUser(t, "alice@panda.test", "PandaMeet123!")
	service := newTestService(t, store, time.Now())
	holdPasswordGate(t, service)

	_, err := service.Login(ctx, LoginInput{
		WorkspaceID: user.WorkspaceID,
		Email:       user.Email,
		Password:    "PandaMeet123!",
	})
	if !errors.Is(err, ErrLoginOverloaded) {
		t.Fatalf("Login() error = %v, want %v", err, ErrLoginOverloaded)
	}
	if len(store.tokens) != 0 {
		t.Fatalf("stored refresh token count = %d, want 0", len(store.tokens))
	}
}

func TestServiceRefreshRotatesRefreshToken(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 6, 22, 12, 0, 0, 0, time.UTC)
	store := newFakeStore(t)
	user := store.addUser(t, "alice@panda.test", "PandaMeet123!")
	service := newTestService(t, store, now)
	login, err := service.Login(ctx, LoginInput{
		WorkspaceID: user.WorkspaceID,
		Email:       user.Email,
		Password:    "PandaMeet123!",
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	original := store.onlyToken(t)

	refreshed, err := service.Refresh(ctx, login.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}

	assertTokenSubject(t, service, refreshed.AccessToken, user)
	if refreshed.RefreshToken == "" {
		t.Fatal("Refresh() refresh token is empty")
	}
	if refreshed.RefreshToken == login.RefreshToken {
		t.Fatal("Refresh() returned the previous refresh token")
	}
	if len(store.tokens) != 2 {
		t.Fatalf("stored refresh token count = %d, want 2", len(store.tokens))
	}
	rotated := store.latestToken(t)
	if original.RevokedAt == nil {
		t.Fatal("original refresh token was not revoked")
	}
	if original.ReplacedByTokenID == nil || *original.ReplacedByTokenID != rotated.ID {
		t.Fatalf("original replacement id = %v, want %s", original.ReplacedByTokenID, rotated.ID)
	}
	if rotated.TokenHash == login.RefreshToken || rotated.TokenHash == refreshed.RefreshToken {
		t.Fatal("rotated token hash must not store a raw refresh token")
	}
}

func TestServiceRefreshRejectsRevokedToken(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore(t)
	user := store.addUser(t, "alice@panda.test", "PandaMeet123!")
	service := newTestService(t, store, time.Now())
	login, err := service.Login(ctx, LoginInput{
		WorkspaceID: user.WorkspaceID,
		Email:       user.Email,
		Password:    "PandaMeet123!",
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	stored := store.onlyToken(t)
	revokedAt := time.Now().UTC()
	stored.RevokedAt = &revokedAt

	_, err = service.Refresh(ctx, login.RefreshToken)
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("Refresh() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
}

func TestServiceLogoutRevokesRefreshToken(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore(t)
	user := store.addUser(t, "alice@panda.test", "PandaMeet123!")
	service := newTestService(t, store, time.Now())
	login, err := service.Login(ctx, LoginInput{
		WorkspaceID: user.WorkspaceID,
		Email:       user.Email,
		Password:    "PandaMeet123!",
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	if err := service.Logout(ctx, login.RefreshToken); err != nil {
		t.Fatalf("Logout() error = %v", err)
	}
	if store.onlyToken(t).RevokedAt == nil {
		t.Fatal("Logout() did not revoke refresh token")
	}
	if _, err := service.Refresh(ctx, login.RefreshToken); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("Refresh() after Logout() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
}

func TestServiceMeReturnsCurrentUser(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore(t)
	user := store.addUser(t, "alice@panda.test", "PandaMeet123!")
	service := newTestService(t, store, time.Now())

	current, err := service.Me(ctx, user.ID)
	if err != nil {
		t.Fatalf("Me() error = %v", err)
	}
	if current.ID != user.ID || current.Email != user.Email || current.DisplayName != user.DisplayName {
		t.Fatalf("Me() user = %+v, want %+v", current, user)
	}
}

func TestServiceMeReturnsUserNotFound(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore(t)
	service := newTestService(t, store, time.Now())

	_, err := service.Me(ctx, uuid.New())
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("Me() error = %v, want %v", err, ErrUserNotFound)
	}
}
