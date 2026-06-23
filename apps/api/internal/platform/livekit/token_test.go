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
	issuer, err := NewTokenIssuer(validIssuerConfig(), func() time.Time {
		return time.Unix(1000, 0).UTC()
	})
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

	claims, grants := verifyToken(t, got.Token)
	if claims.Subject != "user-123" {
		t.Fatalf("Subject = %q, want user-123", claims.Subject)
	}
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
