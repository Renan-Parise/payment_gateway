package repository

import (
	"context"

	"github.com/google/uuid"

	"payment_gateway/internal/domain/plans/entity"
)

type PlanRepository interface {
	Create(ctx context.Context, plan *entity.Plan) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Plan, error)
	GetByExternalID(ctx context.Context, externalID string) (*entity.Plan, error)
	GetByProductID(ctx context.Context, productID string) ([]*entity.Plan, error)
	Update(ctx context.Context, plan *entity.Plan) error
	List(ctx context.Context, opts PlanListOptions) ([]*entity.Plan, error)
}

type PlanListOptions struct {
	Limit  int
	Offset int

	Status    *entity.PlanStatus
	ProductID *string

	IncludeArchived bool
}

func DefaultPlanListOptions() PlanListOptions {
	return PlanListOptions{
		Limit:           50,
		Offset:          0,
		IncludeArchived: false,
	}
}

type PriceRepository interface {
	Create(ctx context.Context, price *entity.Price) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Price, error)
	GetByExternalID(ctx context.Context, externalID string) (*entity.Price, error)
	Update(ctx context.Context, price *entity.Price) error
	ListByPlan(ctx context.Context, planID uuid.UUID) ([]*entity.Price, error)
	ListActivePrices(ctx context.Context, opts PriceListOptions) ([]*entity.Price, error)
}

type PriceListOptions struct {
	Limit  int
	Offset int

	Currency        *string
	BillingInterval *entity.BillingInterval
	ActiveOnly      bool
}

func DefaultPriceListOptions() PriceListOptions {
	return PriceListOptions{
		Limit:      50,
		Offset:     0,
		ActiveOnly: true,
	}
}
