package livekit

import "time"

// Config contains the LiveKit runtime settings used for join token issuance.
type Config struct {
	URL       string
	APIKey    string
	APISecret string
	TokenTTL  time.Duration
}
