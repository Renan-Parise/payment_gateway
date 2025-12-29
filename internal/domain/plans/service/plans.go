package service

import (
	"context"

	"payment_gateway/internal/domain/plans/entity"
)

type PlanService interface {
	CreatePlan(ctx context.Context, req CreatePlanRequest) (*entity.Plan, error)
	GetPlan(ctx context.Context, externalID string) (*entity.Plan, error)
	UpdatePlan(ctx context.Context, externalID string, req UpdatePlanRequest) (*entity.Plan, error)
	ActivatePlan(ctx context.Context, externalID string) (*entity.Plan, error)
	ArchivePlan(ctx context.Context, externalID string) (*entity.Plan, error)
	ListPlans(ctx context.Context, opts ListPlansOptions) (*PlanListResult, error)
	CreatePrice(ctx context.Context, req CreatePriceRequest) (*entity.Price, error)
	GetPrice(ctx context.Context, externalID string) (*entity.Price, error)
	UpdatePrice(ctx context.Context, externalID string, req UpdatePriceRequest) (*entity.Price, error)
	DeactivatePrice(ctx context.Context, externalID string) error
	ListPricesByPlan(ctx context.Context, planExternalID string) ([]*entity.Price, error)
}

type CreatePlanRequest struct {
	ProductID   string `json:"product_id" validate:"required"`
	ProductName string `json:"product_name" validate:"required"`

	Name        string `json:"name" validate:"required"`
	Description string `json:"description,omitempty"`

	Features []entity.PlanFeature `json:"features,omitempty"`

	Metadata map[string]string `json:"metadata,omitempty"`
}

type UpdatePlanRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`

	Features []entity.PlanFeature `json:"features,omitempty"`

	Metadata map[string]string `json:"metadata,omitempty"`
}

type ListPlansOptions struct {
	Limit           int     `json:"limit"`
	Offset          int     `json:"offset"`
	Status          *string `json:"status,omitempty"`
	ProductID       *string `json:"product_id,omitempty"`
	IncludeArchived bool    `json:"include_archived"`
}

type PlanListResult struct {
	Plans      []*entity.Plan `json:"plans"`
	TotalCount int64          `json:"total_count"`
	HasMore    bool           `json:"has_more"`
}

type CreatePriceRequest struct {
	PlanExternalID string `json:"plan_id" validate:"required"`

	Currency   string `json:"currency" validate:"required,len=3"`
	UnitAmount int64  `json:"unit_amount" validate:"required,gt=0"`

	BillingInterval      string `json:"billing_interval" validate:"required,oneof=daily weekly monthly yearly"`
	BillingIntervalCount int    `json:"billing_interval_count" validate:"required,min=1"`

	PricingModel string `json:"pricing_model" validate:"oneof=flat per_unit tiered volume graduated"`

	TierMode *string            `json:"tier_mode,omitempty" validate:"omitempty,oneof=graduated volume"`
	Tiers    []entity.PriceTier `json:"tiers,omitempty"`

	BillingScheme    *string `json:"billing_scheme,omitempty" validate:"omitempty,oneof=per_unit metered"`
	UsageAggregation *string `json:"usage_aggregation,omitempty" validate:"omitempty,oneof=sum max last_ever"`

	TrialPeriodDays int `json:"trial_period_days"`

	Metadata map[string]string `json:"metadata,omitempty"`
}

type UpdatePriceRequest struct {
	Metadata map[string]string `json:"metadata,omitempty"`
}
