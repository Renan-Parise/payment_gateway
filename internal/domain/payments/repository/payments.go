package repository

import (
	"context"

	"github.com/google/uuid"

	"payment_gateway/internal/domain/payments/entity"
)

type PaymentRepository interface {
	Create(ctx context.Context, payment *entity.Payment) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Payment, error)
	GetByExternalID(ctx context.Context, externalID string) (*entity.Payment, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*entity.Payment, error)
	Update(ctx context.Context, payment *entity.Payment) error
	ListByCustomer(ctx context.Context, customerID uuid.UUID, opts ListOptions) ([]*entity.Payment, error)
	ListBySubscription(ctx context.Context, subscriptionID uuid.UUID, opts ListOptions) ([]*entity.Payment, error)
	ListPendingExpired(ctx context.Context, limit int) ([]*entity.Payment, error)
}

type PaymentMethodRepository interface {
	Create(ctx context.Context, pm *entity.PaymentMethod) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.PaymentMethod, error)
	GetByExternalID(ctx context.Context, externalID string) (*entity.PaymentMethod, error)
	Update(ctx context.Context, pm *entity.PaymentMethod) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListByCustomer(ctx context.Context, customerID uuid.UUID) ([]*entity.PaymentMethod, error)
	GetDefaultForCustomer(ctx context.Context, customerID uuid.UUID) (*entity.PaymentMethod, error)
	GetByFingerprint(ctx context.Context, customerID uuid.UUID, fingerprint string) (*entity.PaymentMethod, error)
}

type RefundRepository interface {
	Create(ctx context.Context, refund *entity.Refund) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Refund, error)
	GetByExternalID(ctx context.Context, externalID string) (*entity.Refund, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*entity.Refund, error)
	Update(ctx context.Context, refund *entity.Refund) error
	ListByPayment(ctx context.Context, paymentID uuid.UUID) ([]*entity.Refund, error)
	GetTotalRefundedAmount(ctx context.Context, paymentID uuid.UUID) (entity.Money, error)
}

type ListOptions struct {
	Limit     int
	Offset    int
	Status    *entity.PaymentStatus
	StartDate *int64
	EndDate   *int64
	OrderBy   string
	OrderDesc bool
}

func DefaultListOptions() ListOptions {
	return ListOptions{
		Limit:     20,
		Offset:    0,
		OrderBy:   "created_at",
		OrderDesc: true,
	}
}
