package repository

import (
	"context"

	"github.com/google/uuid"

	"payment_gateway/internal/domain/subscriptions/entity"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, subscription *entity.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Subscription, error)
	GetByExternalID(ctx context.Context, externalID string) (*entity.Subscription, error)
	GetByProviderRef(ctx context.Context, providerName, providerSubscriptionID string) (*entity.Subscription, error)
	Update(ctx context.Context, subscription *entity.Subscription) error
	ListByCustomer(ctx context.Context, customerID uuid.UUID, opts SubscriptionListOptions) ([]*entity.Subscription, error)
	ListByStatus(ctx context.Context, status entity.SubscriptionStatus, opts SubscriptionListOptions) ([]*entity.Subscription, error)
	ListDueForRenewal(ctx context.Context, before int64, limit int) ([]*entity.Subscription, error)
	ListDueForRetry(ctx context.Context, before int64, limit int) ([]*entity.Subscription, error)
	ListScheduledForCancellation(ctx context.Context, before int64, limit int) ([]*entity.Subscription, error)
	ListPausedDueForResume(ctx context.Context, before int64, limit int) ([]*entity.Subscription, error)
}

type SubscriptionListOptions struct {
	Limit  int
	Offset int

	Status *entity.SubscriptionStatus
	PlanID *uuid.UUID

	IncludeTerminal bool
}

func DefaultSubscriptionListOptions() SubscriptionListOptions {
	return SubscriptionListOptions{
		Limit:           20,
		Offset:          0,
		IncludeTerminal: false,
	}
}
