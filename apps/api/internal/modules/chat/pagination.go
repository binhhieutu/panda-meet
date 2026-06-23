package chat

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

type pageToken struct {
	CreatedAt string `json:"created_at"`
	ID        string `json:"id"`
}

func normalizePageSize(size int) (int, error) {
	if size < 0 {
		return 0, ErrInvalidArgument
	}
	if size == 0 {
		return defaultPageSize, nil
	}
	if size > maxPageSize {
		return maxPageSize, nil
	}
	return size, nil
}

func decodePageToken(token string) (*MessageCursor, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, ErrInvalidArgument
	}
	var payload pageToken
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, ErrInvalidArgument
	}
	createdAt, err := time.Parse(time.RFC3339Nano, payload.CreatedAt)
	if err != nil {
		return nil, ErrInvalidArgument
	}
	id, err := uuid.Parse(payload.ID)
	if err != nil || id == uuid.Nil || createdAt.IsZero() {
		return nil, ErrInvalidArgument
	}
	return &MessageCursor{CreatedAt: createdAt, ID: id}, nil
}

func encodePageToken(message Message) (string, error) {
	if message.ID == uuid.Nil || message.CreatedAt.IsZero() {
		return "", ErrInvalidArgument
	}
	payload := pageToken{
		CreatedAt: message.CreatedAt.UTC().Format(time.RFC3339Nano),
		ID:        message.ID.String(),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
