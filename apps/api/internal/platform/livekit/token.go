package livekit

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	lkauth "github.com/livekit/protocol/auth"
)

// JoinTokenInput identifies the room and participant that should receive a token.
type JoinTokenInput struct {
	RoomName            string
	ParticipantIdentity string
}

// JoinToken is the signed LiveKit token payload returned to a joining client.
type JoinToken struct {
	RoomName            string
	ParticipantIdentity string
	Token               string
	URL                 string
}

// TokenIssuer signs LiveKit room join tokens using server-side API credentials.
type TokenIssuer struct {
	config Config
	now    func() time.Time
}

type tokenClaims struct {
	jwt.RegisteredClaims
	lkauth.ClaimGrants
}

// NewTokenIssuer validates LiveKit settings and returns a token issuer.
func NewTokenIssuer(config Config, now func() time.Time) (*TokenIssuer, error) {
	config.URL = strings.TrimSpace(config.URL)
	config.APIKey = strings.TrimSpace(config.APIKey)
	config.APISecret = strings.TrimSpace(config.APISecret)
	if config.URL == "" {
		return nil, errors.New("livekit url must not be empty")
	}
	if err := validateURL(config.URL); err != nil {
		return nil, err
	}
	if config.APIKey == "" {
		return nil, errors.New("livekit api key must not be empty")
	}
	if config.APISecret == "" {
		return nil, errors.New("livekit api secret must not be empty")
	}
	if config.TokenTTL <= 0 {
		return nil, errors.New("livekit token ttl must be positive")
	}
	if now == nil {
		now = time.Now
	}
	return &TokenIssuer{config: config, now: now}, nil
}

func validateURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("livekit url must be valid: %w", err)
	}
	if parsed.Scheme != "ws" && parsed.Scheme != "wss" {
		return errors.New("livekit url scheme must be ws or wss")
	}
	if parsed.Host == "" {
		return errors.New("livekit url host must not be empty")
	}
	return nil
}

// IssueJoinToken signs a LiveKit JWT for a participant to join one room.
func (i *TokenIssuer) IssueJoinToken(input JoinTokenInput) (JoinToken, error) {
	roomName := strings.TrimSpace(input.RoomName)
	identity := strings.TrimSpace(input.ParticipantIdentity)
	if roomName == "" {
		return JoinToken{}, errors.New("room name must not be empty")
	}
	if identity == "" {
		return JoinToken{}, errors.New("participant identity must not be empty")
	}

	allow := true
	issuedAt := i.now().UTC()
	claims := tokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    i.config.APIKey,
			Subject:   identity,
			IssuedAt:  jwt.NewNumericDate(issuedAt),
			NotBefore: jwt.NewNumericDate(issuedAt),
			ExpiresAt: jwt.NewNumericDate(issuedAt.Add(i.config.TokenTTL)),
		},
		ClaimGrants: lkauth.ClaimGrants{
			Identity: identity,
			Video: &lkauth.VideoGrant{
				RoomJoin:     true,
				Room:         roomName,
				CanPublish:   &allow,
				CanSubscribe: &allow,
			},
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(i.config.APISecret))
	if err != nil {
		return JoinToken{}, fmt.Errorf("issue livekit join token: %w", err)
	}

	return JoinToken{
		RoomName:            roomName,
		ParticipantIdentity: identity,
		Token:               token,
		URL:                 i.config.URL,
	}, nil
}
