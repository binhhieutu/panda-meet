package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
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

const (
	testAccessTTL  = 15 * time.Minute
	testRefreshTTL = 14 * 24 * time.Hour
)

type fakeStore struct {
	users      map[uuid.UUID]User
	tokens     map[uuid.UUID]*RefreshToken
	tokenOrder []uuid.UUID
	now        time.Time
}

func newFakeStore(t *testing.T) *fakeStore {
	t.Helper()
	return &fakeStore{
		users:  make(map[uuid.UUID]User),
		tokens: make(map[uuid.UUID]*RefreshToken),
		now:    time.Date(2026, 6, 22, 12, 0, 0, 0, time.UTC),
	}
}

func (s *fakeStore) FindUserByWorkspaceEmail(_ context.Context, workspaceID uuid.UUID, email string) (User, error) {
	for _, user := range s.users {
		if user.WorkspaceID == workspaceID && user.Email == email {
			return user, nil
		}
	}
	return User{}, ErrUserNotFound
}

func (s *fakeStore) FindUserByID(_ context.Context, userID uuid.UUID) (User, error) {
	user, ok := s.users[userID]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return user, nil
}

func (s *fakeStore) CreateRefreshToken(_ context.Context, token RefreshTokenCreate) (RefreshToken, error) {
	refreshToken := RefreshToken{
		ID:        uuid.New(),
		UserID:    token.UserID,
		TokenHash: token.TokenHash,
		ExpiresAt: token.ExpiresAt,
	}
	s.tokens[refreshToken.ID] = &refreshToken
	s.tokenOrder = append(s.tokenOrder, refreshToken.ID)
	return refreshToken, nil
}

func (s *fakeStore) FindRefreshTokenByHash(_ context.Context, tokenHash string) (RefreshToken, error) {
	for _, token := range s.tokens {
		if token.TokenHash == tokenHash {
			return *token, nil
		}
	}
	return RefreshToken{}, ErrInvalidRefreshToken
}

func (s *fakeStore) RevokeRefreshToken(_ context.Context, id uuid.UUID, revokedAt time.Time, replacedByTokenID *uuid.UUID) error {
	token, ok := s.tokens[id]
	if !ok {
		return ErrInvalidRefreshToken
	}
	token.RevokedAt = &revokedAt
	token.ReplacedByTokenID = replacedByTokenID
	return nil
}

func (s *fakeStore) addUser(t *testing.T, email string, password string) User {
	t.Helper()
	hash, err := platformauth.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	user := User{
		ID:           uuid.New(),
		WorkspaceID:  uuid.New(),
		Email:        email,
		DisplayName:  "Alice Panda",
		PasswordHash: hash,
		Role:         "owner",
	}
	s.users[user.ID] = user
	return user
}

func (s *fakeStore) onlyToken(t *testing.T) *RefreshToken {
	t.Helper()
	if len(s.tokens) != 1 {
		t.Fatalf("stored refresh token count = %d, want 1", len(s.tokens))
	}
	for _, token := range s.tokens {
		return token
	}
	t.Fatal("unreachable")
	return nil
}

func (s *fakeStore) latestToken(t *testing.T) *RefreshToken {
	t.Helper()
	if len(s.tokenOrder) == 0 {
		t.Fatal("no refresh tokens stored")
	}
	return s.tokens[s.tokenOrder[len(s.tokenOrder)-1]]
}

func newTestService(t *testing.T, store *fakeStore, now time.Time) *Service {
	t.Helper()
	maker, err := platformauth.NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	service := NewService(ServiceConfig{
		Users:      store,
		Tokens:     store,
		TokenMaker: maker,
		AccessTTL:  testAccessTTL,
		RefreshTTL: testRefreshTTL,
		Now:        func() time.Time { return now },
	})
	return service
}

func assertTokenSubject(t *testing.T, service *Service, token string, user User) {
	t.Helper()
	claims, err := service.tokenMaker.VerifyAccessToken(token)
	if err != nil {
		t.Fatalf("VerifyAccessToken() error = %v", err)
	}
	if claims.UserID != user.ID.String() {
		t.Fatalf("claims user id = %s, want %s", claims.UserID, user.ID)
	}
	if claims.WorkspaceID != user.WorkspaceID.String() {
		t.Fatalf("claims workspace id = %s, want %s", claims.WorkspaceID, user.WorkspaceID)
	}
	if claims.Email != user.Email {
		t.Fatalf("claims email = %s, want %s", claims.Email, user.Email)
	}
}
