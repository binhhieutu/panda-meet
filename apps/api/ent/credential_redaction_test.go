package ent_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
)

func TestUserRedactsPasswordHash(t *testing.T) {
	user := &ent.User{PasswordHash: "secret-password-hash"}

	body, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("marshal user: %v", err)
	}
	if strings.Contains(string(body), user.PasswordHash) {
		t.Fatalf("user JSON leaked password hash: %s", body)
	}
	if strings.Contains(user.String(), user.PasswordHash) {
		t.Fatalf("user String leaked password hash: %s", user.String())
	}
}

func TestRefreshTokenRedactsTokenHash(t *testing.T) {
	refreshToken := &ent.RefreshToken{TokenHash: "secret-refresh-token-hash"}

	body, err := json.Marshal(refreshToken)
	if err != nil {
		t.Fatalf("marshal refresh token: %v", err)
	}
	if strings.Contains(string(body), refreshToken.TokenHash) {
		t.Fatalf("refresh token JSON leaked token hash: %s", body)
	}
	if strings.Contains(refreshToken.String(), refreshToken.TokenHash) {
		t.Fatalf("refresh token String leaked token hash: %s", refreshToken.String())
	}
}
