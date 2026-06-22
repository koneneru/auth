package model

import "time"

type RefreshToken struct {
	ID        uint64
	UserID    uint64
	Token     string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

func NewRefreshToken(userID uint64, token string, expiresAt time.Time) RefreshToken {
	return RefreshToken{
		ID:        userID,
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		RevokedAt: nil,
		CreatedAt: time.Now(),
	}
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}
