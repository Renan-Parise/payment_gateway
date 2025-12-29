package webhooks

import (
	"context"
	"errors"
	"time"

	"payment_gateway/internal/providers"
)

var (
	ErrWebhookInvalidSignature = errors.New("invalid webhook signature")
	ErrWebhookExpired          = errors.New("webhook timestamp expired")
	ErrWebhookDuplicate        = errors.New("webhook already processed")
	ErrWebhookUnknownProvider  = errors.New("unknown webhook provider")
	ErrWebhookUnknownEventType = errors.New("unknown webhook event type")
	ErrWebhookProcessingFailed = errors.New("webhook processing failed")
)

type WebhookRequest struct {
	ProviderName string
	Payload      []byte
	Signature    string
	Timestamp    string
	Headers      map[string]string
	ReceivedAt   time.Time
	RequestID    string
}

type WebhookVerifier interface {
	Verify(ctx context.Context, req WebhookRequest) error
}

type WebhookVerifierFactory interface {
	GetVerifier(providerName string) (WebhookVerifier, error)
}

type DefaultWebhookVerifier struct {
	provider providers.PaymentProvider
}

func NewDefaultWebhookVerifier(provider providers.PaymentProvider) *DefaultWebhookVerifier {
	return &DefaultWebhookVerifier{provider: provider}
}

func (v *DefaultWebhookVerifier) Verify(ctx context.Context, req WebhookRequest) error {
	return v.provider.VerifyWebhook(ctx, req.Payload, req.Signature, req.Timestamp)
}

type WebhookNormalizer interface {
	Normalize(ctx context.Context, req WebhookRequest) (*providers.NormalizedWebhookEvent, error)
}

type DefaultWebhookNormalizer struct {
	provider providers.PaymentProvider
}

func NewDefaultWebhookNormalizer(provider providers.PaymentProvider) *DefaultWebhookNormalizer {
	return &DefaultWebhookNormalizer{provider: provider}
}

func (n *DefaultWebhookNormalizer) Normalize(ctx context.Context, req WebhookRequest) (*providers.NormalizedWebhookEvent, error) {
	return n.provider.NormalizeWebhook(ctx, req.Payload)
}

type WebhookIdempotencyStore interface {
	Check(ctx context.Context, eventID string) (bool, error)
	Mark(ctx context.Context, eventID string, ttl time.Duration) error
	Remove(ctx context.Context, eventID string) error
}

type ProcessedWebhook struct {
	EventID      string    `json:"event_id"`
	ProviderName string    `json:"provider_name"`
	EventType    string    `json:"event_type"`
	ProcessedAt  time.Time `json:"processed_at"`
	Success      bool      `json:"success"`
	Error        string    `json:"error,omitempty"`
}

type WebhookIdempotencyRepository interface {
	Insert(ctx context.Context, record ProcessedWebhook) error
	GetByEventID(ctx context.Context, eventID string) (*ProcessedWebhook, error)
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
}

type WebhookHandler interface {
	Handle(ctx context.Context, event *providers.NormalizedWebhookEvent) error
	CanHandle(eventType providers.WebhookEventType) bool
}

type WebhookRouter interface {
	Register(eventTypes []providers.WebhookEventType, handler WebhookHandler)
	Route(ctx context.Context, event *providers.NormalizedWebhookEvent) error
}

type WebhookProcessor interface {
	Process(ctx context.Context, req WebhookRequest) (*WebhookResult, error)
}

type WebhookResult struct {
	Success          bool          `json:"success"`
	Error            string        `json:"error,omitempty"`
	EventID          string        `json:"event_id"`
	EventType        string        `json:"event_type"`
	AlreadyProcessed bool          `json:"already_processed"`
	ProcessingTime   time.Duration `json:"processing_time"`
}

type WebhookConfig struct {
	TimestampTolerance time.Duration
	IdempotencyTTL     time.Duration
	MaxRetries         int
	RetryBackoff       time.Duration
	RetryMaxDelay      time.Duration
	ProcessingTimeout  time.Duration
}

func DefaultWebhookConfig() WebhookConfig {
	return WebhookConfig{
		TimestampTolerance: 5 * time.Minute,
		IdempotencyTTL:     7 * 24 * time.Hour,
		MaxRetries:         3,
		RetryBackoff:       time.Second,
		RetryMaxDelay:      time.Minute,
		ProcessingTimeout:  30 * time.Second,
	}
}

type OutboundWebhook struct {
	ID          string            `json:"id"`
	Endpoint    string            `json:"endpoint"`
	EventType   string            `json:"event_type"`
	Payload     []byte            `json:"payload"`
	Signature   string            `json:"signature"`
	Headers     map[string]string `json:"headers"`
	CreatedAt   time.Time         `json:"created_at"`
	SentAt      *time.Time        `json:"sent_at,omitempty"`
	StatusCode  *int              `json:"status_code,omitempty"`
	RetryCount  int               `json:"retry_count"`
	NextRetryAt *time.Time        `json:"next_retry_at,omitempty"`
	Error       string            `json:"error,omitempty"`
}

type OutboundWebhookSender interface {
	Send(ctx context.Context, webhook OutboundWebhook) error
	ScheduleRetry(ctx context.Context, webhook OutboundWebhook) error
}

type OutboundWebhookRepository interface {
	Insert(ctx context.Context, webhook OutboundWebhook) error
	Update(ctx context.Context, webhook OutboundWebhook) error
	GetPendingRetries(ctx context.Context, before time.Time, limit int) ([]OutboundWebhook, error)
	GetByEventType(ctx context.Context, eventType string, limit int) ([]OutboundWebhook, error)
}

type WebhookEndpoint struct {
	ID          string    `json:"id"`
	URL         string    `json:"url"`
	Secret      string    `json:"-"`
	EventTypes  []string  `json:"event_types"`
	Active      bool      `json:"active"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type WebhookEndpointRepository interface {
	Create(ctx context.Context, endpoint WebhookEndpoint) error
	GetByID(ctx context.Context, id string) (*WebhookEndpoint, error)
	Update(ctx context.Context, endpoint WebhookEndpoint) error
	Delete(ctx context.Context, id string) error
	ListActive(ctx context.Context) ([]WebhookEndpoint, error)
	GetByEventType(ctx context.Context, eventType string) ([]WebhookEndpoint, error)
}
