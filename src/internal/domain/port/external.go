package port

import (
	"context"
	"time"
)

// TokenService handles JWT creation and validation.
type TokenService interface {
	GenerateAccessToken(userID, email string) (string, error)
	GenerateRefreshToken(userID string) (string, string, error) // token, tokenID, error
	ValidateAccessToken(token string) (userID, email string, err error)
	ValidateRefreshToken(token string) (userID, tokenID string, err error)
}

// CacheService handles Redis cache operations.
type CacheService interface {
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error)
}

// EmailService handles sending emails.
type EmailService interface {
	Send(ctx context.Context, to, subject, htmlBody string) error
}

// JobQueue handles background job enqueueing.
type JobQueue interface {
	Enqueue(ctx context.Context, taskType string, payload interface{}) error
	EnqueueIn(ctx context.Context, taskType string, delay time.Duration, payload interface{}) error
}
