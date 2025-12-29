package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"
)

var (
	ErrIdempotencyKeyMissing  = errors.New("idempotency key is required")
	ErrIdempotencyKeyTooLong  = errors.New("idempotency key exceeds maximum length")
	ErrIdempotencyKeyConflict = errors.New("request conflicts with previous request using this key")
	ErrIdempotencyKeyExpired  = errors.New("idempotency key has expired")
)

const MaxKeyLength = 255

const DefaultTTL = 24 * time.Hour

type IdempotencyKey struct {
	Value        string
	Hash         string
	ResourceType string
}

func NewIdempotencyKey(key string, resourceType string) (*IdempotencyKey, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyMissing
	}
	if len(key) > MaxKeyLength {
		return nil, ErrIdempotencyKeyTooLong
	}

	hash := sha256.Sum256([]byte(key + ":" + resourceType))

	return &IdempotencyKey{
		Value:        key,
		Hash:         hex.EncodeToString(hash[:]),
		ResourceType: resourceType,
	}, nil
}

type IdempotencyRecord struct {
	Key          string    `json:"key"`
	Hash         string    `json:"hash"`
	ResourceType string    `json:"resource_type"`
	ResourceID   string    `json:"resource_id"`
	RequestHash  string    `json:"request_hash"`
	StatusCode   int       `json:"status_code"`
	Response     []byte    `json:"response"`
	CreatedAt    time.Time `json:"created_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func (r *IdempotencyRecord) IsExpired() bool {
	return time.Now().UTC().After(r.ExpiresAt)
}

type IdempotencyStore interface {
	Get(ctx context.Context, hash string) (*IdempotencyRecord, error)
	Set(ctx context.Context, record IdempotencyRecord) error
	Delete(ctx context.Context, hash string) error
	Cleanup(ctx context.Context) (int64, error)
}

type IdempotencyHandler interface {
	Process(ctx context.Context, key *IdempotencyKey, requestHash string) (*IdempotencyRecord, bool, error)
	Complete(ctx context.Context, key *IdempotencyKey, resourceID string, statusCode int, response []byte) error
	Fail(ctx context.Context, key *IdempotencyKey) error
}

func HashRequest(params ...string) string {
	combined := ""
	for _, p := range params {
		combined += p + "|"
	}
	hash := sha256.Sum256([]byte(combined))
	return hex.EncodeToString(hash[:])
}

type IdempotencyConfig struct {
	TTL             time.Duration
	LockTimeout     time.Duration
	CleanupInterval time.Duration
}

func DefaultIdempotencyConfig() IdempotencyConfig {
	return IdempotencyConfig{
		TTL:             24 * time.Hour,
		LockTimeout:     5 * time.Minute,
		CleanupInterval: 1 * time.Hour,
	}
}
