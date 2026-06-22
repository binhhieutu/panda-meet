package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestServiceLoginRejectsInactiveUser(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore(t)
	user := store.addUser(t, "alice@panda.test", "PandaMeet123!")
	user.Active = false
	store.users[user.ID] = user
	service := newTestService(t, store, time.Now())

	_, err := service.Login(ctx, LoginInput{
		WorkspaceID: user.WorkspaceID,
		Email:       user.Email,
		Password:    "PandaMeet123!",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want %v", err, ErrInvalidCredentials)
	}
	if len(store.tokens) != 0 {
		t.Fatalf("stored refresh token count = %d, want 0", len(store.tokens))
	}
}

func TestServiceRefreshRejectsExpiredToken(t *testing.T) {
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
	store.onlyToken(t).ExpiresAt = now.Add(-time.Minute)

	_, err = service.Refresh(ctx, login.RefreshToken)
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("Refresh() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
}

func TestServiceRefreshRejectsEmptyToken(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore(t)
	service := newTestService(t, store, time.Now())

	_, err := service.Refresh(ctx, "")
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("Refresh() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
}

func TestServiceRefreshRejectsUnknownToken(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore(t)
	service := newTestService(t, store, time.Now())

	_, err := service.Refresh(ctx, uuid.NewString())
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("Refresh() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
}

func TestServiceRefreshRejectsInactiveUser(t *testing.T) {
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
	user.Active = false
	store.users[user.ID] = user

	_, err = service.Refresh(ctx, login.RefreshToken)
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("Refresh() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
	if len(store.tokens) != 1 {
		t.Fatalf("stored refresh token count = %d, want 1", len(store.tokens))
	}
}

func TestServiceMeRejectsInactiveUser(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore(t)
	user := store.addUser(t, "alice@panda.test", "PandaMeet123!")
	user.Active = false
	store.users[user.ID] = user
	service := newTestService(t, store, time.Now())

	_, err := service.Me(ctx, user.ID)
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Me() error = %v, want %v", err, ErrUnauthorized)
	}
}

func TestServiceRefreshRejectsStaleTokenWithoutReplacement(t *testing.T) {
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
	store.revokeAfterFind = true

	refreshed, err := service.Refresh(ctx, login.RefreshToken)
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("Refresh() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
	if refreshed.RefreshToken != "" || refreshed.AccessToken != "" {
		t.Fatalf("Refresh() session = %+v, want empty session", refreshed)
	}
	if len(store.tokens) != 1 {
		t.Fatalf("stored refresh token count = %d, want 1", len(store.tokens))
	}
}
