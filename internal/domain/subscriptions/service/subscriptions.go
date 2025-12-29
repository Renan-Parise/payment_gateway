package service

import (
	"context"

	"github.com/google/uuid"

	"payment_gateway/internal/domain/subscriptions/entity"
)

type SubscriptionService interface {
	CreateSubscription(ctx context.Context, req CreateSubscriptionRequest) (*SubscriptionResult, error)
	GetSubscription(ctx context.Context, externalID string) (*entity.Subscription, error)
	UpdateSubscription(ctx context.Context, externalID string, req UpdateSubscriptionRequest) (*entity.Subscription, error)
	CancelSubscription(ctx context.Context, externalID string, req CancelSubscriptionRequest) (*entity.Subscription, error)
	PauseSubscription(ctx context.Context, externalID string, req PauseSubscriptionRequest) (*entity.Subscription, error)
	ResumeSubscription(ctx context.Context, externalID string) (*entity.Subscription, error)
	ListSubscriptionsByCustomer(ctx context.Context, customerID uuid.UUID, opts ListSubscriptionsOptions) (*SubscriptionListResult, error)
	AddSubscriptionItem(ctx context.Context, externalID string, req AddSubscriptionItemRequest) (*entity.Subscription, error)
	RemoveSubscriptionItem(ctx context.Context, externalID string, itemID uuid.UUID) (*entity.Subscription, error)
	ChangeSubscriptionPlan(ctx context.Context, externalID string, req ChangePlanRequest) (*entity.Subscription, error)
	ProcessRenewal(ctx context.Context, subscriptionID uuid.UUID) error
	ProcessPaymentRetry(ctx context.Context, subscriptionID uuid.UUID) error
	ProcessScheduledCancellation(ctx context.Context, subscriptionID uuid.UUID) error
	ProcessScheduledResume(ctx context.Context, subscriptionID uuid.UUID) error
	ProcessSubscriptionWebhook(ctx context.Context, event NormalizedSubscriptionEvent) error
}

type CreateSubscriptionRequest struct {
	IdempotencyKey string `json:"idempotency_key" validate:"required"`

	CustomerExternalID string `json:"customer_id" validate:"required"`

	Items []SubscriptionItemInput `json:"items" validate:"required,min=1"`

	BillingInterval      string `json:"billing_interval" validate:"required,oneof=daily weekly monthly yearly"`
	BillingIntervalCount int    `json:"billing_interval_count" validate:"required,min=1"`
	BillingAnchor        *int   `json:"billing_anchor,omitempty"`

	PaymentMethodID *string `json:"payment_method_id,omitempty"`

	TrialDays *int `json:"trial_days,omitempty"`

	Metadata map[string]string `json:"metadata,omitempty"`
}

type SubscriptionItemInput struct {
	PriceExternalID string `json:"price_id" validate:"required"`
	Quantity        int    `json:"quantity" validate:"required,min=1"`
}

type SubscriptionResult struct {
	Subscription *entity.Subscription `json:"subscription"`
	IsExisting   bool                 `json:"is_existing"`
}

type UpdateSubscriptionRequest struct {
	PaymentMethodID *string           `json:"payment_method_id,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
}

type CancelSubscriptionRequest struct {
	Reason    string `json:"reason" validate:"required,oneof=customer_request payment_failure plan_change fraud other"`
	Immediate bool   `json:"immediate"`
}

type PauseSubscriptionRequest struct {
	ResumeAt *int64 `json:"resume_at,omitempty"`
}

type AddSubscriptionItemRequest struct {
	PriceExternalID string `json:"price_id" validate:"required"`
	Quantity        int    `json:"quantity" validate:"required,min=1"`
}

type ChangePlanRequest struct {
	NewPriceExternalID string `json:"new_price_id" validate:"required"`
	ProrationBehavior  string `json:"proration_behavior" validate:"oneof=create_prorations none always_invoice"`
}

type ListSubscriptionsOptions struct {
	Limit           int     `json:"limit"`
	Offset          int     `json:"offset"`
	Status          *string `json:"status,omitempty"`
	IncludeTerminal bool    `json:"include_terminal"`
}

type SubscriptionListResult struct {
	Subscriptions []*entity.Subscription `json:"subscriptions"`
	TotalCount    int64                  `json:"total_count"`
	HasMore       bool                   `json:"has_more"`
}

type NormalizedSubscriptionEvent struct {
	EventID            string     `json:"event_id"`
	EventType          string     `json:"event_type"`
	ProviderName       string     `json:"provider_name"`
	ProviderRefID      string     `json:"provider_ref_id"`
	SubscriptionID     *uuid.UUID `json:"subscription_id,omitempty"`
	Status             string     `json:"status,omitempty"`
	CancellationReason *string    `json:"cancellation_reason,omitempty"`

	OccurredAt int64 `json:"occurred_at"`
}
