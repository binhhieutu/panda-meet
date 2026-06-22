package auth

import (
	"testing"
	"time"
)

func TestIssueAndVerifyAccessToken(t *testing.T) {
	maker, err := NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	maker.now = func() time.Time { return time.Unix(1000, 0).UTC() }

	token, err := maker.IssueAccessToken(TokenSubject{
		UserID:      "user-1",
		WorkspaceID: "workspace-1",
		Email:       "alice@panda.test",
	}, time.Hour)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}

	claims, err := maker.VerifyAccessToken(token)
	if err != nil {
		t.Fatalf("VerifyAccessToken() error = %v", err)
	}
	if claims.UserID != "user-1" || claims.WorkspaceID != "workspace-1" || claims.Email != "alice@panda.test" {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestVerifyAccessTokenRejectsWrongSecret(t *testing.T) {
	maker, err := NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	token, err := maker.IssueAccessToken(TokenSubject{
		UserID:      "user-1",
		WorkspaceID: "workspace-1",
		Email:       "alice@panda.test",
	}, time.Hour)
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}

	other, err := NewTokenMaker("abcdefghijabcdefghijabcdefghijab", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	if _, err := other.VerifyAccessToken(token); err == nil {
		t.Fatal("VerifyAccessToken() error = nil, want error")
	}
}
