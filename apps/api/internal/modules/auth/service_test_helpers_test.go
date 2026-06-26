package auth

import (
	"context"
	"testing"
	"time"

	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

const (
	testAccessTTL  = 15 * time.Minute
	testRefreshTTL = 14 * 24 * time.Hour
)

type fakeStore struct {
	users           map[uuid.UUID]User
	tokens          map[uuid.UUID]*RefreshToken
	tokenOrder      []uuid.UUID
	revokeAfterFind bool
}

func newFakeStore(t *testing.T) *fakeStore {
	t.Helper()
	return &fakeStore{
		users:  make(map[uuid.UUID]User),
		tokens: make(map[uuid.UUID]*RefreshToken),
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
			found := *token
			if s.revokeAfterFind {
				revokedAt := time.Now().UTC()
				token.RevokedAt = &revokedAt
			}
			return found, nil
		}
	}
	return RefreshToken{}, ErrInvalidRefreshToken
}

func (s *fakeStore) RotateRefreshToken(_ context.Context, currentTokenID uuid.UUID, replacement RefreshTokenCreate, revokedAt time.Time) (RefreshToken, error) {
	current, ok := s.tokens[currentTokenID]
	if !ok || current.RevokedAt != nil {
		return RefreshToken{}, ErrInvalidRefreshToken
	}
	next := RefreshToken{
		ID:        uuid.New(),
		UserID:    replacement.UserID,
		TokenHash: replacement.TokenHash,
		ExpiresAt: replacement.ExpiresAt,
	}
	s.tokens[next.ID] = &next
	s.tokenOrder = append(s.tokenOrder, next.ID)
	current.RevokedAt = &revokedAt
	current.ReplacedByTokenID = &next.ID
	return next, nil
}

func (s *fakeStore) RevokeRefreshToken(_ context.Context, id uuid.UUID, revokedAt time.Time, replacedByTokenID *uuid.UUID) error {
	token, ok := s.tokens[id]
	if !ok {
		return ErrInvalidRefreshToken
	}
	if token.RevokedAt != nil {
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
		Active:       true,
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
	return NewService(ServiceConfig{
		Users:      store,
		Tokens:     store,
		TokenMaker: maker,
		AccessTTL:  testAccessTTL,
		RefreshTTL: testRefreshTTL,
		Now:        func() time.Time { return now },
		LoginBackpressure: LoginBackpressureConfig{
			MaxConcurrent: 1,
			QueueLimit:    0,
			QueueTimeout:  time.Millisecond,
		},
	})
}

func holdPasswordGate(t *testing.T, service *Service) {
	t.Helper()
	release, err := service.loginGate.acquire(context.Background())
	if err != nil {
		t.Fatalf("loginGate.acquire() error = %v", err)
	}
	t.Cleanup(release)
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
