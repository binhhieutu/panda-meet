package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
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

func TestVerifyAccessTokenRejectsMissingCustomClaims(t *testing.T) {
	maker, err := NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	maker.now = func() time.Time { return time.Unix(1000, 0).UTC() }

	tests := map[string]AccessClaims{
		"missing user id": {
			WorkspaceID:      "workspace-1",
			Email:            "alice@panda.test",
			RegisteredClaims: registeredClaims("user-1", maker.now()),
		},
		"missing workspace id": {
			UserID:           "user-1",
			Email:            "alice@panda.test",
			RegisteredClaims: registeredClaims("user-1", maker.now()),
		},
		"missing email": {
			UserID:           "user-1",
			WorkspaceID:      "workspace-1",
			RegisteredClaims: registeredClaims("user-1", maker.now()),
		},
	}

	for name, claims := range tests {
		t.Run(name, func(t *testing.T) {
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(maker.secret)
			if err != nil {
				t.Fatalf("SignedString() error = %v", err)
			}
			if _, err := maker.VerifyAccessToken(token); err == nil {
				t.Fatal("VerifyAccessToken() error = nil, want error")
			}
		})
	}
}

func TestVerifyAccessTokenRejectsSubjectMismatch(t *testing.T) {
	maker, err := NewTokenMaker("01234567890123456789012345678901", "panda-meet-test")
	if err != nil {
		t.Fatalf("NewTokenMaker() error = %v", err)
	}
	now := time.Unix(1000, 0).UTC()
	maker.now = func() time.Time { return now }
	claims := AccessClaims{
		UserID:           "user-1",
		WorkspaceID:      "workspace-1",
		Email:            "alice@panda.test",
		RegisteredClaims: registeredClaims("other-user", now),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(maker.secret)
	if err != nil {
		t.Fatalf("SignedString() error = %v", err)
	}

	if _, err := maker.VerifyAccessToken(token); err == nil {
		t.Fatal("VerifyAccessToken() error = nil, want error")
	}
}

func registeredClaims(subject string, now time.Time) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Issuer:    "panda-meet-test",
		Subject:   subject,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}
}
