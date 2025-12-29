package events

import (
	"time"

	"github.com/google/uuid"
)

type Event interface {
	EventID() string
	EventType() string
	OccurredAt() time.Time
	AggregateID() uuid.UUID
	AggregateType() string
	Version() int
}

type BaseEvent struct {
	ID            string    `json:"id"`
	Type          string    `json:"type"`
	Timestamp     time.Time `json:"timestamp"`
	AggID         uuid.UUID `json:"aggregate_id"`
	AggType       string    `json:"aggregate_type"`
	SchemaVersion int       `json:"version"`
}

func (e BaseEvent) EventID() string        { return e.ID }
func (e BaseEvent) EventType() string      { return e.Type }
func (e BaseEvent) OccurredAt() time.Time  { return e.Timestamp }
func (e BaseEvent) AggregateID() uuid.UUID { return e.AggID }
func (e BaseEvent) AggregateType() string  { return e.AggType }
func (e BaseEvent) Version() int           { return e.SchemaVersion }

func NewBaseEvent(eventType string, aggregateID uuid.UUID, aggregateType string) BaseEvent {
	return BaseEvent{
		ID:            uuid.New().String(),
		Type:          eventType,
		Timestamp:     time.Now().UTC(),
		AggID:         aggregateID,
		AggType:       aggregateType,
		SchemaVersion: 1,
	}
}

type PaymentCreated struct {
	BaseEvent
	CustomerID     uuid.UUID  `json:"customer_id"`
	SubscriptionID *uuid.UUID `json:"subscription_id,omitempty"`
	Amount         int64      `json:"amount"`
	Currency       string     `json:"currency"`
	PaymentType    string     `json:"payment_type"`
	ExternalID     string     `json:"external_id"`
}

type PaymentPending struct {
	BaseEvent
	CustomerID uuid.UUID `json:"customer_id"`
	ExternalID string    `json:"external_id"`
	ExpiresAt  *int64    `json:"expires_at,omitempty"`
}

type PaymentSucceeded struct {
	BaseEvent
	CustomerID     uuid.UUID  `json:"customer_id"`
	SubscriptionID *uuid.UUID `json:"subscription_id,omitempty"`
	Amount         int64      `json:"amount"`
	Currency       string     `json:"currency"`
	ExternalID     string     `json:"external_id"`
}

type PaymentFailed struct {
	BaseEvent
	CustomerID     uuid.UUID  `json:"customer_id"`
	SubscriptionID *uuid.UUID `json:"subscription_id,omitempty"`
	Amount         int64      `json:"amount"`
	Currency       string     `json:"currency"`
	ExternalID     string     `json:"external_id"`
	FailureCode    string     `json:"failure_code"`
	FailureMessage string     `json:"failure_message"`
}

type PaymentCanceled struct {
	BaseEvent
	CustomerID uuid.UUID `json:"customer_id"`
	ExternalID string    `json:"external_id"`
	Reason     string    `json:"reason,omitempty"`
}

type PaymentRefunded struct {
	BaseEvent
	CustomerID     uuid.UUID `json:"customer_id"`
	RefundID       uuid.UUID `json:"refund_id"`
	RefundedAmount int64     `json:"refunded_amount"`
	Currency       string    `json:"currency"`
	ExternalID     string    `json:"external_id"`
	IsFullRefund   bool      `json:"is_full_refund"`
}

type RefundCreated struct {
	BaseEvent
	PaymentID    uuid.UUID `json:"payment_id"`
	PaymentExtID string    `json:"payment_external_id"`
	CustomerID   uuid.UUID `json:"customer_id"`
	Amount       int64     `json:"amount"`
	Currency     string    `json:"currency"`
	Reason       string    `json:"reason"`
	ExternalID   string    `json:"external_id"`
}

type RefundSucceeded struct {
	BaseEvent
	PaymentID  uuid.UUID `json:"payment_id"`
	CustomerID uuid.UUID `json:"customer_id"`
	Amount     int64     `json:"amount"`
	Currency   string    `json:"currency"`
	ExternalID string    `json:"external_id"`
}

type RefundFailed struct {
	BaseEvent
	PaymentID      uuid.UUID `json:"payment_id"`
	CustomerID     uuid.UUID `json:"customer_id"`
	Amount         int64     `json:"amount"`
	ExternalID     string    `json:"external_id"`
	FailureCode    string    `json:"failure_code"`
	FailureMessage string    `json:"failure_message"`
}

type SubscriptionCreated struct {
	BaseEvent
	CustomerID      uuid.UUID `json:"customer_id"`
	PlanID          uuid.UUID `json:"plan_id"`
	ExternalID      string    `json:"external_id"`
	BillingInterval string    `json:"billing_interval"`
	TrialDays       int       `json:"trial_days,omitempty"`
}

type SubscriptionActivated struct {
	BaseEvent
	CustomerID  uuid.UUID `json:"customer_id"`
	ExternalID  string    `json:"external_id"`
	PeriodStart int64     `json:"period_start"`
	PeriodEnd   int64     `json:"period_end"`
	FromTrial   bool      `json:"from_trial"`
}

type SubscriptionRenewed struct {
	BaseEvent
	CustomerID  uuid.UUID `json:"customer_id"`
	ExternalID  string    `json:"external_id"`
	CycleNumber int       `json:"cycle_number"`
	PeriodStart int64     `json:"period_start"`
	PeriodEnd   int64     `json:"period_end"`
	Amount      int64     `json:"amount"`
	Currency    string    `json:"currency"`
}

type SubscriptionPaused struct {
	BaseEvent
	CustomerID uuid.UUID `json:"customer_id"`
	ExternalID string    `json:"external_id"`
	ResumeAt   *int64    `json:"resume_at,omitempty"`
}

type SubscriptionResumed struct {
	BaseEvent
	CustomerID  uuid.UUID `json:"customer_id"`
	ExternalID  string    `json:"external_id"`
	PeriodStart int64     `json:"period_start"`
	PeriodEnd   int64     `json:"period_end"`
}

type SubscriptionPastDue struct {
	BaseEvent
	CustomerID    uuid.UUID `json:"customer_id"`
	ExternalID    string    `json:"external_id"`
	FailureCount  int       `json:"failure_count"`
	NextRetryAt   *int64    `json:"next_retry_at,omitempty"`
	FailureReason string    `json:"failure_reason"`
}

type SubscriptionCanceled struct {
	BaseEvent
	CustomerID  uuid.UUID `json:"customer_id"`
	ExternalID  string    `json:"external_id"`
	Reason      string    `json:"reason"`
	Immediate   bool      `json:"immediate"`
	EffectiveAt int64     `json:"effective_at"`
}

type SubscriptionExpired struct {
	BaseEvent
	CustomerID uuid.UUID `json:"customer_id"`
	ExternalID string    `json:"external_id"`
	Reason     string    `json:"reason"`
}

type SubscriptionPlanChanged struct {
	BaseEvent
	CustomerID  uuid.UUID `json:"customer_id"`
	ExternalID  string    `json:"external_id"`
	OldPlanID   uuid.UUID `json:"old_plan_id"`
	NewPlanID   uuid.UUID `json:"new_plan_id"`
	OldPriceID  uuid.UUID `json:"old_price_id"`
	NewPriceID  uuid.UUID `json:"new_price_id"`
	EffectiveAt int64     `json:"effective_at"`
}

type CustomerCreated struct {
	BaseEvent
	SourceType string `json:"source_type"`
	SourceID   string `json:"source_id"`
	Email      string `json:"email"`
	ExternalID string `json:"external_id"`
}

type CustomerUpdated struct {
	BaseEvent
	ExternalID string   `json:"external_id"`
	Changes    []string `json:"changes"`
}

type CustomerSuspended struct {
	BaseEvent
	ExternalID string `json:"external_id"`
	Reason     string `json:"reason"`
}

type CustomerReactivated struct {
	BaseEvent
	ExternalID string `json:"external_id"`
}

type CustomerArchived struct {
	BaseEvent
	ExternalID string `json:"external_id"`
}

type PaymentMethodAttached struct {
	BaseEvent
	CustomerID uuid.UUID `json:"customer_id"`
	Type       string    `json:"type"`
	Last4      string    `json:"last4,omitempty"`
	Brand      string    `json:"brand,omitempty"`
	ExternalID string    `json:"external_id"`
	IsDefault  bool      `json:"is_default"`
}

type PaymentMethodDetached struct {
	BaseEvent
	CustomerID uuid.UUID `json:"customer_id"`
	ExternalID string    `json:"external_id"`
}

type PaymentMethodDefaultChanged struct {
	BaseEvent
	CustomerID        uuid.UUID  `json:"customer_id"`
	NewDefaultID      uuid.UUID  `json:"new_default_id"`
	PreviousDefaultID *uuid.UUID `json:"previous_default_id,omitempty"`
}

type PaymentMethodExpiring struct {
	BaseEvent
	CustomerID  uuid.UUID `json:"customer_id"`
	ExternalID  string    `json:"external_id"`
	ExpiryMonth int       `json:"expiry_month"`
	ExpiryYear  int       `json:"expiry_year"`
}
