package model

import "time"

type OAuthRegistrationSession struct {
	ID             string
	TokenHash      []byte
	Provider       string
	ProviderUserID string
	Email          string
	ExpiresAt      time.Time
	ConsumedAt     *time.Time
	CreatedAt      time.Time
}
