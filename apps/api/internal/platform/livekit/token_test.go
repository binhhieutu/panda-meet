package livekit

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	lkauth "github.com/livekit/protocol/auth"
)

const (
	testURL       = "ws://127.0.0.1:7880"
	testAPIKey    = "devkey"
	testAPISecret = "devsecretdevsecretdevsecret12"
)

func TestNewTokenIssuerRejectsMissingConfig(t *testing.T) {
	tests := map[string]Config{
		"missing url":        {APIKey: testAPIKey, APISecret: testAPISecret, TokenTTL: time.Hour},
		"missing api key":    {URL: testURL, APISecret: testAPISecret, TokenTTL: time.Hour},
		"missing api secret": {URL: testURL, APIKey: testAPIKey, TokenTTL: time.Hour},
		"missing ttl":        {URL: testURL, APIKey: testAPIKey, APISecret: testAPISecret},
		"malformed url":      {URL: "://livekit:7880", APIKey: testAPIKey, APISecret: testAPISecret, TokenTTL: time.Hour},
		"missing url host":   {URL: "ws://", APIKey: testAPIKey, APISecret: testAPISecret, TokenTTL: time.Hour},
		"invalid url scheme": {URL: "http://livekit:7880", APIKey: testAPIKey, APISecret: testAPISecret, TokenTTL: time.Hour},
	}

	for name, cfg := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := NewTokenIssuer(cfg, nil); err == nil {
				t.Fatal("NewTokenIssuer() error = nil, want error")
			}
		})
	}
}

func TestIssueJoinTokenReturnsLiveKitJoinToken(t *testing.T) {
	issuedAt := time.Now().UTC().Truncate(time.Second).Add(-time.Minute)
	tokenTTL := time.Hour
	config := validIssuerConfig()
	config.TokenTTL = tokenTTL
	issuer, err := NewTokenIssuer(config, func() time.Time { return issuedAt })
	if err != nil {
		t.Fatalf("NewTokenIssuer() error = %v", err)
	}

	got, err := issuer.IssueJoinToken(JoinTokenInput{
		RoomName:            "standup-room",
		ParticipantIdentity: "user-123",
	})
	if err != nil {
		t.Fatalf("IssueJoinToken() error = %v", err)
	}

	if got.RoomName != "standup-room" {
		t.Fatalf("RoomName = %q, want standup-room", got.RoomName)
	}
	if got.ParticipantIdentity != "user-123" {
		t.Fatalf("ParticipantIdentity = %q, want user-123", got.ParticipantIdentity)
	}
	if got.URL != testURL {
		t.Fatalf("URL = %q, want %q", got.URL, testURL)
	}
	if got.Token == "" {
		t.Fatal("Token is empty")
	}

	claims := verifySignedClaims(t, got.Token)
	if claims.Subject != "user-123" {
		t.Fatalf("Subject = %q, want user-123", claims.Subject)
	}
	assertTimeClaim(t, "IssuedAt", claims.IssuedAt, issuedAt)
	assertTimeClaim(t, "NotBefore", claims.NotBefore, issuedAt)
	assertTimeClaim(t, "ExpiresAt", claims.ExpiresAt, issuedAt.Add(tokenTTL))

	_, grants := verifyToken(t, got.Token)
	if grants.Identity != "user-123" {
		t.Fatalf("Identity = %q, want user-123", grants.Identity)
	}
	if grants.Video == nil {
		t.Fatal("Video grant is nil")
	}
	if !grants.Video.RoomJoin {
		t.Fatal("RoomJoin = false, want true")
	}
	if grants.Video.Room != "standup-room" {
		t.Fatalf("Room = %q, want standup-room", grants.Video.Room)
	}
	if !grants.Video.GetCanPublish() {
		t.Fatal("CanPublish = false, want true")
	}
	if !grants.Video.GetCanSubscribe() {
		t.Fatal("CanSubscribe = false, want true")
	}
}

func TestIssueJoinTokenRejectsMissingInput(t *testing.T) {
	issuer, err := NewTokenIssuer(validIssuerConfig(), nil)
	if err != nil {
		t.Fatalf("NewTokenIssuer() error = %v", err)
	}

	tests := map[string]JoinTokenInput{
		"missing room":     {ParticipantIdentity: "user-123"},
		"missing identity": {RoomName: "standup-room"},
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := issuer.IssueJoinToken(input); err == nil {
				t.Fatal("IssueJoinToken() error = nil, want error")
			}
		})
	}
}

func validIssuerConfig() Config {
	return Config{
		URL:       testURL,
		APIKey:    testAPIKey,
		APISecret: testAPISecret,
		TokenTTL:  time.Hour,
	}
}

func verifySignedClaims(t *testing.T, raw string) tokenClaims {
	t.Helper()
	claims := &tokenClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) {
		return []byte(testAPISecret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithoutClaimsValidation())
	if err != nil {
		t.Fatalf("ParseWithClaims() error = %v", err)
	}
	if !token.Valid {
		t.Fatal("ParseWithClaims() token invalid")
	}
	return *claims
}

func verifyToken(t *testing.T, raw string) (*jwt.RegisteredClaims, *lkauth.ClaimGrants) {
	t.Helper()
	verifier, err := lkauth.ParseAPIToken(raw)
	if err != nil {
		t.Fatalf("ParseAPIToken() error = %v", err)
	}
	claims, grants, err := verifier.Verify(testAPISecret)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if verifier.APIKey() != testAPIKey {
		t.Fatalf("APIKey = %q, want %q", verifier.APIKey(), testAPIKey)
	}
	return claims, grants
}

func assertTimeClaim(t *testing.T, name string, got *jwt.NumericDate, want time.Time) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s = nil, want %s", name, want.Format(time.RFC3339))
	}
	if !got.Time.Equal(want) {
		t.Fatalf("%s = %s, want %s", name, got.Time.Format(time.RFC3339), want.Format(time.RFC3339))
	}
}
