package service

import (
	"context"

	"github.com/google/uuid"

	"payment_gateway/internal/domain/payments/entity"
)

type PaymentService interface {
	CreatePayment(ctx context.Context, req CreatePaymentRequest) (*PaymentResult, error)
	GetPayment(ctx context.Context, externalID string) (*entity.Payment, error)
	CancelPayment(ctx context.Context, externalID string, idempotencyKey string) (*PaymentResult, error)
	ProcessPaymentWebhook(ctx context.Context, event NormalizedPaymentEvent) error
	ListPaymentsByCustomer(ctx context.Context, customerID uuid.UUID, opts ListPaymentsOptions) (*PaymentListResult, error)
	CreateRefund(ctx context.Context, req CreateRefundRequest) (*RefundResult, error)
	GetRefund(ctx context.Context, externalID string) (*entity.Refund, error)
	ListRefundsByPayment(ctx context.Context, paymentExternalID string) ([]*entity.Refund, error)
	AttachPaymentMethod(ctx context.Context, req AttachPaymentMethodRequest) (*entity.PaymentMethod, error)
	DetachPaymentMethod(ctx context.Context, externalID string) error
	ListPaymentMethods(ctx context.Context, customerID uuid.UUID) ([]*entity.PaymentMethod, error)
	SetDefaultPaymentMethod(ctx context.Context, customerID uuid.UUID, paymentMethodExternalID string) error
}

type CreatePaymentRequest struct {
	IdempotencyKey string `json:"idempotency_key" validate:"required"`

	CustomerID uuid.UUID `json:"customer_id" validate:"required"`
	Amount     int64     `json:"amount" validate:"required,gt=0"`
	Currency   string    `json:"currency" validate:"required,len=3"`

	PaymentType string `json:"payment_type" validate:"required,oneof=one_time recurring subscription"`

	PaymentMethodID *string `json:"payment_method_id,omitempty"`

	SubscriptionID *uuid.UUID `json:"subscription_id,omitempty"`

	Description string            `json:"description,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type PaymentResult struct {
	Payment    *entity.Payment `json:"payment"`
	IsExisting bool            `json:"is_existing"`

	ClientData *PaymentClientData `json:"client_data,omitempty"`
}

type PaymentClientData struct {
	CheckoutURL string `json:"checkout_url,omitempty"`

	QRCode      string `json:"qr_code,omitempty"`
	QRCodeImage string `json:"qr_code_image,omitempty"`

	BarcodeNumber string `json:"barcode_number,omitempty"`
	DigitableLine string `json:"digitable_line,omitempty"`
	PDFUrl        string `json:"pdf_url,omitempty"`

	ExpiresAt *int64 `json:"expires_at,omitempty"`
}

type CreateRefundRequest struct {
	IdempotencyKey string `json:"idempotency_key" validate:"required"`

	PaymentExternalID string `json:"payment_id" validate:"required"`
	Amount            *int64 `json:"amount,omitempty"`

	Reason string `json:"reason" validate:"required,oneof=requested_by_customer duplicate fraudulent service_not_provided other"`
	Notes  string `json:"notes,omitempty"`
}

type RefundResult struct {
	Refund     *entity.Refund `json:"refund"`
	IsExisting bool           `json:"is_existing"`
}

type AttachPaymentMethodRequest struct {
	CustomerID uuid.UUID `json:"customer_id" validate:"required"`
	Type       string    `json:"type" validate:"required"`

	Token string `json:"token" validate:"required"`

	BillingAddress *entity.Address `json:"billing_address,omitempty"`

	SetAsDefault bool `json:"set_as_default"`
}

type ListPaymentsOptions struct {
	Limit     int     `json:"limit"`
	Offset    int     `json:"offset"`
	Status    *string `json:"status,omitempty"`
	StartDate *int64  `json:"start_date,omitempty"`
	EndDate   *int64  `json:"end_date,omitempty"`
}

type PaymentListResult struct {
	Payments   []*entity.Payment `json:"payments"`
	TotalCount int64             `json:"total_count"`
	HasMore    bool              `json:"has_more"`
}

type NormalizedPaymentEvent struct {
	EventID       string `json:"event_id"`
	EventType     string `json:"event_type"`
	ProviderName  string `json:"provider_name"`
	ProviderRefID string `json:"provider_ref_id"`

	PaymentID *uuid.UUID `json:"payment_id,omitempty"`

	Status         string `json:"status,omitempty"`
	FailureCode    string `json:"failure_code,omitempty"`
	FailureMessage string `json:"failure_message,omitempty"`

	RefundAmount *int64 `json:"refund_amount,omitempty"`

	RawPayload []byte `json:"-"`

	OccurredAt int64 `json:"occurred_at"`
}

type RetryPolicy struct {
	MaxRetries     int
	InitialBackoff int64
	MaxBackoff     int64
	BackoffFactor  float64
}

func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxRetries:     3,
		InitialBackoff: 1000,
		MaxBackoff:     30000,
		BackoffFactor:  2.0,
	}
}
