package livekit

import (
	"errors"
	"fmt"
	"strings"
	"time"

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

// NewTokenIssuer validates LiveKit settings and returns a token issuer.
func NewTokenIssuer(config Config, now func() time.Time) (*TokenIssuer, error) {
	config.URL = strings.TrimSpace(config.URL)
	config.APIKey = strings.TrimSpace(config.APIKey)
	config.APISecret = strings.TrimSpace(config.APISecret)
	if config.URL == "" {
		return nil, errors.New("livekit url must not be empty")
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
	token, err := lkauth.NewAccessToken(i.config.APIKey, i.config.APISecret).
		SetIdentity(identity).
		SetValidFor(i.config.TokenTTL).
		SetVideoGrant(&lkauth.VideoGrant{
			RoomJoin:     true,
			Room:         roomName,
			CanPublish:   &allow,
			CanSubscribe: &allow,
		}).
		ToJWT()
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
