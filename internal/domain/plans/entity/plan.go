package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type PlanStatus string

const (
	PlanStatusActive   PlanStatus = "active"
	PlanStatusArchived PlanStatus = "archived"
	PlanStatusDraft    PlanStatus = "draft"
)

type PricingModel string

const (
	PricingModelFlat      PricingModel = "flat"
	PricingModelPerUnit   PricingModel = "per_unit"
	PricingModelTiered    PricingModel = "tiered"
	PricingModelVolume    PricingModel = "volume"
	PricingModelGraduated PricingModel = "graduated"
)

type TierMode string

const (
	TierModeGraduated TierMode = "graduated"
	TierModeVolume    TierMode = "volume"
)

type BillingScheme string

const (
	BillingSchemePerUnit BillingScheme = "per_unit"
	BillingSchemeMetered BillingScheme = "metered"
)

type UsageAggregation string

const (
	UsageAggregationSum      UsageAggregation = "sum"
	UsageAggregationMax      UsageAggregation = "max"
	UsageAggregationLastEver UsageAggregation = "last_ever"
)

var (
	ErrPlanNotFound      = errors.New("plan not found")
	ErrPriceNotFound     = errors.New("price not found")
	ErrPlanArchived      = errors.New("plan is archived")
	ErrPriceNotActive    = errors.New("price is not active")
	ErrInvalidTierConfig = errors.New("invalid tier configuration")
)

type PriceTier struct {
	UpTo       *int64 `json:"up_to,omitempty"`
	UnitAmount int64  `json:"unit_amount"`
	FlatAmount int64  `json:"flat_amount"`
}

type Plan struct {
	ID          uuid.UUID         `json:"id"`
	ExternalID  string            `json:"external_id"`
	ProductID   string            `json:"product_id"`
	ProductName string            `json:"product_name"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Status      PlanStatus        `json:"status"`
	Features    []PlanFeature     `json:"features,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	DeletedAt   *time.Time        `json:"deleted_at,omitempty"`
	Version     int64             `json:"version"`
}

type PlanFeature struct {
	FeatureID   string `json:"feature_id"`
	FeatureName string `json:"feature_name"`
	Value       string `json:"value"`
}

func NewPlan(productID, productName, name string) *Plan {
	id := uuid.New()
	now := time.Now().UTC()

	return &Plan{
		ID:          id,
		ExternalID:  "plan_" + id.String()[:8],
		ProductID:   productID,
		ProductName: productName,
		Name:        name,
		Status:      PlanStatusDraft,
		Features:    make([]PlanFeature, 0),
		Metadata:    make(map[string]string),
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     1,
	}
}

func (p *Plan) Activate() {
	p.Status = PlanStatusActive
	p.UpdatedAt = time.Now().UTC()
	p.Version++
}

func (p *Plan) Archive() {
	p.Status = PlanStatusArchived
	p.UpdatedAt = time.Now().UTC()
	p.Version++
}

func (p *Plan) IsActive() bool {
	return p.Status == PlanStatusActive
}

func (p *Plan) AddFeature(feature PlanFeature) {
	p.Features = append(p.Features, feature)
	p.UpdatedAt = time.Now().UTC()
	p.Version++
}

type Price struct {
	ID                   uuid.UUID         `json:"id"`
	ExternalID           string            `json:"external_id"`
	PlanID               uuid.UUID         `json:"plan_id"`
	Currency             string            `json:"currency"`
	UnitAmount           int64             `json:"unit_amount"`
	BillingInterval      BillingInterval   `json:"billing_interval"`
	BillingIntervalCount int               `json:"billing_interval_count"`
	PricingModel         PricingModel      `json:"pricing_model"`
	BillingScheme        BillingScheme     `json:"billing_scheme"`
	TierMode             *TierMode         `json:"tier_mode,omitempty"`
	Tiers                []PriceTier       `json:"tiers,omitempty"`
	UsageAggregation     *UsageAggregation `json:"usage_aggregation,omitempty"`
	TrialPeriodDays      int               `json:"trial_period_days"`
	Active               bool              `json:"active"`
	Metadata             map[string]string `json:"metadata,omitempty"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`
	Version              int64             `json:"version"`
}

type BillingInterval string

const (
	BillingIntervalDaily   BillingInterval = "daily"
	BillingIntervalWeekly  BillingInterval = "weekly"
	BillingIntervalMonthly BillingInterval = "monthly"
	BillingIntervalYearly  BillingInterval = "yearly"
)

func NewPrice(
	planID uuid.UUID,
	currency string,
	unitAmount int64,
	interval BillingInterval,
	intervalCount int,
) *Price {
	id := uuid.New()
	now := time.Now().UTC()

	return &Price{
		ID:                   id,
		ExternalID:           "price_" + id.String()[:8],
		PlanID:               planID,
		Currency:             currency,
		UnitAmount:           unitAmount,
		BillingInterval:      interval,
		BillingIntervalCount: intervalCount,
		PricingModel:         PricingModelFlat,
		BillingScheme:        BillingSchemePerUnit,
		Active:               true,
		Metadata:             make(map[string]string),
		CreatedAt:            now,
		UpdatedAt:            now,
		Version:              1,
	}
}

func (p *Price) SetTieredPricing(mode TierMode, tiers []PriceTier) error {
	if len(tiers) == 0 {
		return ErrInvalidTierConfig
	}

	for i, tier := range tiers {
		if i < len(tiers)-1 && tier.UpTo == nil {
			return ErrInvalidTierConfig
		}
		if i > 0 && tier.UpTo != nil && tiers[i-1].UpTo != nil && *tier.UpTo <= *tiers[i-1].UpTo {
			return ErrInvalidTierConfig
		}
	}

	p.PricingModel = PricingModelTiered
	p.TierMode = &mode
	p.Tiers = tiers
	p.UpdatedAt = time.Now().UTC()
	p.Version++
	return nil
}

func (p *Price) SetMeteredBilling(aggregation UsageAggregation) {
	p.BillingScheme = BillingSchemeMetered
	p.UsageAggregation = &aggregation
	p.UpdatedAt = time.Now().UTC()
	p.Version++
}

func (p *Price) Deactivate() {
	p.Active = false
	p.UpdatedAt = time.Now().UTC()
	p.Version++
}

func (p *Price) IsUsable() bool {
	return p.Active
}

func (p *Price) CalculateAmount(quantity int) int64 {
	switch p.PricingModel {
	case PricingModelFlat:
		return p.UnitAmount
	case PricingModelPerUnit:
		return p.UnitAmount * int64(quantity)
	case PricingModelTiered, PricingModelGraduated:
		return p.calculateTieredAmount(quantity, p.TierMode != nil && *p.TierMode == TierModeVolume)
	case PricingModelVolume:
		return p.calculateVolumeAmount(quantity)
	default:
		return p.UnitAmount * int64(quantity)
	}
}

func (p *Price) calculateTieredAmount(quantity int, isVolume bool) int64 {
	if len(p.Tiers) == 0 {
		return p.UnitAmount * int64(quantity)
	}

	if isVolume {
		return p.calculateVolumeAmount(quantity)
	}

	var total int64
	remaining := int64(quantity)
	previousUpTo := int64(0)

	for _, tier := range p.Tiers {
		tierUpTo := int64(0)
		if tier.UpTo != nil {
			tierUpTo = *tier.UpTo
		} else {
			tierUpTo = remaining + previousUpTo
		}

		tierQuantity := tierUpTo - previousUpTo
		if tierQuantity > remaining {
			tierQuantity = remaining
		}

		total += tier.FlatAmount + (tier.UnitAmount * tierQuantity)
		remaining -= tierQuantity
		previousUpTo = tierUpTo

		if remaining <= 0 {
			break
		}
	}

	return total
}

func (p *Price) calculateVolumeAmount(quantity int) int64 {
	for _, tier := range p.Tiers {
		if tier.UpTo == nil || int64(quantity) <= *tier.UpTo {
			return tier.FlatAmount + (tier.UnitAmount * int64(quantity))
		}
	}
	if len(p.Tiers) > 0 {
		lastTier := p.Tiers[len(p.Tiers)-1]
		return lastTier.FlatAmount + (lastTier.UnitAmount * int64(quantity))
	}
	return p.UnitAmount * int64(quantity)
}
