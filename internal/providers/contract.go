package providers

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrProviderNotFound          = errors.New("provider not found")
	ErrProviderUnavailable       = errors.New("provider temporarily unavailable")
	ErrProviderAuthFailed        = errors.New("provider authentication failed")
	ErrProviderRateLimited       = errors.New("provider rate limit exceeded")
	ErrProviderInvalidRequest    = errors.New("invalid request to provider")
	ErrProviderPaymentDeclined   = errors.New("payment declined by provider")
	ErrProviderTimeout           = errors.New("provider request timeout")
	ErrWebhookVerificationFailed = errors.New("webhook signature verification failed")
)

type ProviderError struct {
	Code         string
	Message      string
	ProviderCode string
	ProviderMsg  string
	Retryable    bool
	RetryAfter   *time.Duration
}

func (e *ProviderError) Error() string {
	return e.Message
}

type ProviderCapabilities struct {
	SupportsCards          bool
	SupportsPix            bool
	SupportsBankSlip       bool
	SupportsBankTransfer   bool
	SupportsWallet         bool
	SupportsSubscriptions  bool
	SupportsRefunds        bool
	SupportsPartialRefunds bool
	SupportsPreAuth        bool
	SupportsCapture        bool
	SupportsWebhooks       bool
	WebhookSignature       string
	SupportedCurrencies    []string
}

type PaymentProvider interface {
	Name() string
	Capabilities() ProviderCapabilities
	CreateCustomer(ctx context.Context, req CreateCustomerRequest) (*CustomerResult, error)
	UpdateCustomer(ctx context.Context, providerCustomerID string, req UpdateCustomerRequest) error
	DeleteCustomer(ctx context.Context, providerCustomerID string) error
	AttachPaymentMethod(ctx context.Context, req AttachPaymentMethodRequest) (*PaymentMethodResult, error)
	DetachPaymentMethod(ctx context.Context, providerPaymentMethodID string) error
	CreatePayment(ctx context.Context, req CreatePaymentRequest) (*PaymentResult, error)
	GetPayment(ctx context.Context, providerPaymentID string) (*PaymentResult, error)
	CancelPayment(ctx context.Context, providerPaymentID string, idempotencyKey string) error
	CapturePayment(ctx context.Context, providerPaymentID string, amount int64, idempotencyKey string) (*PaymentResult, error)
	CreateRefund(ctx context.Context, req CreateRefundRequest) (*RefundResult, error)
	GetRefund(ctx context.Context, providerRefundID string) (*RefundResult, error)
	CreateSubscription(ctx context.Context, req CreateSubscriptionRequest) (*SubscriptionResult, error)
	UpdateSubscription(ctx context.Context, providerSubscriptionID string, req UpdateSubscriptionRequest) (*SubscriptionResult, error)
	CancelSubscription(ctx context.Context, providerSubscriptionID string, immediate bool) error
	PauseSubscription(ctx context.Context, providerSubscriptionID string) error
	ResumeSubscription(ctx context.Context, providerSubscriptionID string) error
	VerifyWebhook(ctx context.Context, payload []byte, signature string, timestamp string) error
	NormalizeWebhook(ctx context.Context, payload []byte) (*NormalizedWebhookEvent, error)
}

type CreateCustomerRequest struct {
	InternalID     uuid.UUID
	IdempotencyKey string
	Email          string
	Name           string
	Phone          string
	TaxID          string
	Metadata       map[string]string
}

type UpdateCustomerRequest struct {
	Email    *string
	Name     *string
	Phone    *string
	TaxID    *string
	Metadata map[string]string
}

type CustomerResult struct {
	ProviderCustomerID string
	Metadata           map[string]string
}

type AttachPaymentMethodRequest struct {
	ProviderCustomerID string
	IdempotencyKey     string
	Token              string
	Type               string
	SetAsDefault       bool
}

type PaymentMethodResult struct {
	ProviderPaymentMethodID string
	Type                    string
	Last4                   string
	Brand                   string
	ExpiryMonth             int
	ExpiryYear              int
	Fingerprint             string
	Metadata                map[string]string
}

type CreatePaymentRequest struct {
	InternalID              uuid.UUID
	IdempotencyKey          string
	ProviderCustomerID      string
	ProviderPaymentMethodID *string
	Amount                  int64
	Currency                string
	Description             string
	Capture                 bool
	Metadata                map[string]string
	SuccessURL              string
	CancelURL               string
}

type PaymentResult struct {
	ProviderPaymentID string
	Status            ProviderPaymentStatus
	Amount            int64
	Currency          string
	FailureCode       string
	FailureMessage    string
	CheckoutURL       string
	QRCode            string
	QRCodeImage       string
	BarcodeNumber     string
	DigitableLine     string
	PDFUrl            string
	ExpiresAt         *time.Time

	Metadata map[string]string
}

type ProviderPaymentStatus string

const (
	ProviderPaymentStatusPending        ProviderPaymentStatus = "pending"
	ProviderPaymentStatusProcessing     ProviderPaymentStatus = "processing"
	ProviderPaymentStatusSucceeded      ProviderPaymentStatus = "succeeded"
	ProviderPaymentStatusFailed         ProviderPaymentStatus = "failed"
	ProviderPaymentStatusCanceled       ProviderPaymentStatus = "canceled"
	ProviderPaymentStatusRequiresAction ProviderPaymentStatus = "requires_action"
)

type CreateRefundRequest struct {
	ProviderPaymentID string
	IdempotencyKey    string
	Amount            *int64
	Reason            string
	Metadata          map[string]string
}

type RefundResult struct {
	ProviderRefundID string
	Status           ProviderRefundStatus
	Amount           int64
	Currency         string
	FailureCode      string
	FailureMessage   string
	Metadata         map[string]string
}

type ProviderRefundStatus string

const (
	ProviderRefundStatusPending   ProviderRefundStatus = "pending"
	ProviderRefundStatusSucceeded ProviderRefundStatus = "succeeded"
	ProviderRefundStatusFailed    ProviderRefundStatus = "failed"
)

type CreateSubscriptionRequest struct {
	InternalID              uuid.UUID
	IdempotencyKey          string
	ProviderCustomerID      string
	ProviderPaymentMethodID *string
	Items                   []SubscriptionItemRequest
	BillingInterval         string
	BillingIntervalCount    int
	TrialDays               int
	Metadata                map[string]string
}

type SubscriptionItemRequest struct {
	ProviderPriceID string
	Amount          int64
	Currency        string
	Quantity        int
}

type UpdateSubscriptionRequest struct {
	ProviderPaymentMethodID *string
	Items                   []SubscriptionItemRequest
	ProrationBehavior       string
	Metadata                map[string]string
}

type SubscriptionResult struct {
	ProviderSubscriptionID string
	Status                 ProviderSubscriptionStatus
	CurrentPeriodStart     time.Time
	CurrentPeriodEnd       time.Time
	TrialStart             *time.Time
	TrialEnd               *time.Time
	CanceledAt             *time.Time
	Metadata               map[string]string
}

type ProviderSubscriptionStatus string

const (
	ProviderSubscriptionStatusActive   ProviderSubscriptionStatus = "active"
	ProviderSubscriptionStatusPastDue  ProviderSubscriptionStatus = "past_due"
	ProviderSubscriptionStatusPaused   ProviderSubscriptionStatus = "paused"
	ProviderSubscriptionStatusCanceled ProviderSubscriptionStatus = "canceled"
	ProviderSubscriptionStatusTrialing ProviderSubscriptionStatus = "trialing"
)

type NormalizedWebhookEvent struct {
	EventID                string
	EventType              WebhookEventType
	ProviderName           string
	OccurredAt             time.Time
	ProviderPaymentID      string
	ProviderRefundID       string
	ProviderSubscriptionID string
	ProviderCustomerID     string
	PaymentStatus          *ProviderPaymentStatus
	RefundStatus           *ProviderRefundStatus
	SubscriptionStatus     *ProviderSubscriptionStatus
	FailureCode            string
	FailureMessage         string
	Amount                 *int64
	Currency               string
	RawPayload             []byte
}

type WebhookEventType string

const (
	WebhookEventPaymentCreated        WebhookEventType = "payment.created"
	WebhookEventPaymentSucceeded      WebhookEventType = "payment.succeeded"
	WebhookEventPaymentFailed         WebhookEventType = "payment.failed"
	WebhookEventPaymentCanceled       WebhookEventType = "payment.canceled"
	WebhookEventPaymentExpired        WebhookEventType = "payment.expired"
	WebhookEventRefundCreated         WebhookEventType = "refund.created"
	WebhookEventRefundSucceeded       WebhookEventType = "refund.succeeded"
	WebhookEventRefundFailed          WebhookEventType = "refund.failed"
	WebhookEventSubscriptionCreated   WebhookEventType = "subscription.created"
	WebhookEventSubscriptionActivated WebhookEventType = "subscription.activated"
	WebhookEventSubscriptionUpdated   WebhookEventType = "subscription.updated"
	WebhookEventSubscriptionPaused    WebhookEventType = "subscription.paused"
	WebhookEventSubscriptionResumed   WebhookEventType = "subscription.resumed"
	WebhookEventSubscriptionCanceled  WebhookEventType = "subscription.canceled"
	WebhookEventSubscriptionExpired   WebhookEventType = "subscription.expired"
	WebhookEventInvoicePaid           WebhookEventType = "invoice.paid"
	WebhookEventInvoicePaymentFailed  WebhookEventType = "invoice.payment_failed"
	WebhookEventCustomerCreated       WebhookEventType = "customer.created"
	WebhookEventCustomerUpdated       WebhookEventType = "customer.updated"
	WebhookEventCustomerDeleted       WebhookEventType = "customer.deleted"
	WebhookEventPaymentMethodAttached WebhookEventType = "payment_method.attached"
	WebhookEventPaymentMethodDetached WebhookEventType = "payment_method.detached"
	WebhookEventPaymentMethodExpiring WebhookEventType = "payment_method.expiring"
	WebhookEventUnknown               WebhookEventType = "unknown"
)
