package events

import (
	"context"
)

type EventPublisher interface {
	Publish(ctx context.Context, event Event) error
	PublishBatch(ctx context.Context, events []Event) error
	PublishAsync(ctx context.Context, event Event, callback ErrorCallback)
}

type ErrorCallback func(event Event, err error)

type EventSubscriber interface {
	Subscribe(ctx context.Context, eventTypes []string, handler EventHandler) error
	Unsubscribe(ctx context.Context, eventTypes []string) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

type EventHandler interface {
	Handle(ctx context.Context, event Event) error
}

type EventHandlerFunc func(ctx context.Context, event Event) error

func (f EventHandlerFunc) Handle(ctx context.Context, event Event) error {
	return f(ctx, event)
}

type EventStore interface {
	Append(ctx context.Context, aggregateID string, events []Event, expectedVersion int64) error
	Load(ctx context.Context, aggregateID string) ([]Event, error)
	LoadFrom(ctx context.Context, aggregateID string, fromVersion int64) ([]Event, error)
}

type OutboxEntry struct {
	ID          string `json:"id"`
	EventID     string `json:"event_id"`
	EventType   string `json:"event_type"`
	Payload     []byte `json:"payload"`
	CreatedAt   int64  `json:"created_at"`
	ProcessedAt *int64 `json:"processed_at"`
	RetryCount  int    `json:"retry_count"`
	LastError   string `json:"last_error,omitempty"`
}

type OutboxRepository interface {
	Insert(ctx context.Context, entry OutboxEntry) error
	GetPending(ctx context.Context, limit int) ([]OutboxEntry, error)
	MarkProcessed(ctx context.Context, id string) error
	MarkFailed(ctx context.Context, id string, err error) error
	DeleteProcessed(ctx context.Context, olderThan int64) (int64, error)
}

type OutboxProcessor interface {
	Process(ctx context.Context) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

const (
	TopicPayments         = "payments"
	TopicSubscriptions    = "subscriptions"
	TopicCustomers        = "customers"
	TopicPaymentMethods   = "payment_methods"
	TopicRefunds          = "refunds"
	TopicWebhooksInbound  = "webhooks_inbound"
	TopicWebhooksOutbound = "webhooks_outbound"
)

func GetTopicForEvent(eventType string) string {
	switch {
	case containsPrefix(eventType, "payment."):
		return TopicPayments
	case containsPrefix(eventType, "subscription."):
		return TopicSubscriptions
	case containsPrefix(eventType, "customer."):
		return TopicCustomers
	case containsPrefix(eventType, "payment_method."):
		return TopicPaymentMethods
	case containsPrefix(eventType, "refund."):
		return TopicRefunds
	default:
		return TopicPayments
	}
}

func containsPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}
