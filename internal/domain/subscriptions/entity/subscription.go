package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type SubscriptionStatus string

const (
	SubscriptionStatusCreated  SubscriptionStatus = "created"
	SubscriptionStatusActive   SubscriptionStatus = "active"
	SubscriptionStatusPaused   SubscriptionStatus = "paused"
	SubscriptionStatusPastDue  SubscriptionStatus = "past_due"
	SubscriptionStatusCanceled SubscriptionStatus = "canceled"
	SubscriptionStatusExpired  SubscriptionStatus = "expired"
)

func (s SubscriptionStatus) IsTerminal() bool {
	return s == SubscriptionStatusCanceled || s == SubscriptionStatusExpired
}

func (s SubscriptionStatus) IsActive() bool {
	return s == SubscriptionStatusActive || s == SubscriptionStatusPastDue
}

type BillingInterval string

const (
	BillingIntervalDaily   BillingInterval = "daily"
	BillingIntervalWeekly  BillingInterval = "weekly"
	BillingIntervalMonthly BillingInterval = "monthly"
	BillingIntervalYearly  BillingInterval = "yearly"
)

type CancellationReason string

const (
	CancellationReasonCustomerRequest CancellationReason = "customer_request"
	CancellationReasonPaymentFailure  CancellationReason = "payment_failure"
	CancellationReasonPlanChange      CancellationReason = "plan_change"
	CancellationReasonFraud           CancellationReason = "fraud"
	CancellationReasonOther           CancellationReason = "other"
)

var (
	ErrSubscriptionNotFound          = errors.New("subscription not found")
	ErrSubscriptionAlreadyExists     = errors.New("subscription already exists")
	ErrInvalidSubscriptionTransition = errors.New("invalid subscription state transition")
	ErrSubscriptionNotCancelable     = errors.New("subscription cannot be canceled in current state")
	ErrSubscriptionAlreadyCanceled   = errors.New("subscription is already canceled")
)

type BillingCycle struct {
	Number    int       `json:"number"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

func (bc *BillingCycle) IsCurrentlyActive() bool {
	now := time.Now().UTC()
	return now.After(bc.StartDate) && now.Before(bc.EndDate)
}

type SubscriptionItem struct {
	ID         uuid.UUID `json:"id"`
	PlanID     uuid.UUID `json:"plan_id"`
	PriceID    uuid.UUID `json:"price_id"`
	Quantity   int       `json:"quantity"`
	UnitAmount int64     `json:"unit_amount"`
	Currency   string    `json:"currency"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (si *SubscriptionItem) TotalAmount() int64 {
	return si.UnitAmount * int64(si.Quantity)
}

type Subscription struct {
	ID                   uuid.UUID           `json:"id"`
	ExternalID           string              `json:"external_id"`
	CustomerID           uuid.UUID           `json:"customer_id"`
	PaymentMethodID      *uuid.UUID          `json:"payment_method_id,omitempty"`
	Items                []SubscriptionItem  `json:"items"`
	BillingInterval      BillingInterval     `json:"billing_interval"`
	BillingIntervalCount int                 `json:"billing_interval_count"`
	BillingAnchor        int                 `json:"billing_anchor"`
	CurrentCycle         BillingCycle        `json:"current_cycle"`
	Status               SubscriptionStatus  `json:"status"`
	TrialStart           *time.Time          `json:"trial_start,omitempty"`
	TrialEnd             *time.Time          `json:"trial_end,omitempty"`
	CancelAt             *time.Time          `json:"cancel_at,omitempty"`
	CanceledAt           *time.Time          `json:"canceled_at,omitempty"`
	CancellationReason   *CancellationReason `json:"cancellation_reason,omitempty"`
	PauseStart           *time.Time          `json:"pause_start,omitempty"`
	PauseEnd             *time.Time          `json:"pause_end,omitempty"`
	PauseResumeAt        *time.Time          `json:"pause_resume_at,omitempty"`
	FailedPaymentCount   int                 `json:"failed_payment_count"`
	LastPaymentError     string              `json:"last_payment_error,omitempty"`
	NextRetryAt          *time.Time          `json:"next_retry_at,omitempty"`
	ProviderRef          *ProviderReference  `json:"-"`
	Metadata             map[string]string   `json:"metadata,omitempty"`
	CreatedAt            time.Time           `json:"created_at"`
	UpdatedAt            time.Time           `json:"updated_at"`
	Version              int64               `json:"version"`
}

type ProviderReference struct {
	ProviderName           string `json:"provider_name"`
	ProviderSubscriptionID string `json:"provider_subscription_id"`
	ProviderMetadata       []byte `json:"provider_metadata,omitempty"`
}

func NewSubscription(
	customerID uuid.UUID,
	interval BillingInterval,
	intervalCount int,
) *Subscription {
	id := uuid.New()
	now := time.Now().UTC()

	return &Subscription{
		ID:                   id,
		ExternalID:           "sub_" + id.String()[:8],
		CustomerID:           customerID,
		Items:                make([]SubscriptionItem, 0),
		BillingInterval:      interval,
		BillingIntervalCount: intervalCount,
		Status:               SubscriptionStatusCreated,
		Metadata:             make(map[string]string),
		CreatedAt:            now,
		UpdatedAt:            now,
		Version:              1,
	}
}

var subscriptionTransitions = map[SubscriptionStatus][]SubscriptionStatus{
	SubscriptionStatusCreated:  {SubscriptionStatusActive, SubscriptionStatusCanceled},
	SubscriptionStatusActive:   {SubscriptionStatusPaused, SubscriptionStatusPastDue, SubscriptionStatusCanceled},
	SubscriptionStatusPaused:   {SubscriptionStatusActive, SubscriptionStatusCanceled},
	SubscriptionStatusPastDue:  {SubscriptionStatusActive, SubscriptionStatusExpired, SubscriptionStatusCanceled},
	SubscriptionStatusCanceled: {},
	SubscriptionStatusExpired:  {},
}

func (s *Subscription) CanTransitionTo(newStatus SubscriptionStatus) bool {
	allowed, ok := subscriptionTransitions[s.Status]
	if !ok {
		return false
	}
	for _, status := range allowed {
		if status == newStatus {
			return true
		}
	}
	return false
}

func (s *Subscription) transitionTo(newStatus SubscriptionStatus) error {
	if !s.CanTransitionTo(newStatus) {
		return ErrInvalidSubscriptionTransition
	}
	s.Status = newStatus
	s.UpdatedAt = time.Now().UTC()
	s.Version++
	return nil
}

func (s *Subscription) Activate(cycle BillingCycle) error {
	if err := s.transitionTo(SubscriptionStatusActive); err != nil {
		return err
	}
	s.CurrentCycle = cycle
	s.FailedPaymentCount = 0
	s.LastPaymentError = ""
	s.NextRetryAt = nil
	return nil
}

func (s *Subscription) MarkPastDue(errorMessage string, nextRetry *time.Time) error {
	if err := s.transitionTo(SubscriptionStatusPastDue); err != nil {
		return err
	}
	s.FailedPaymentCount++
	s.LastPaymentError = errorMessage
	s.NextRetryAt = nextRetry
	return nil
}

func (s *Subscription) Pause(resumeAt *time.Time) error {
	if err := s.transitionTo(SubscriptionStatusPaused); err != nil {
		return err
	}
	now := time.Now().UTC()
	s.PauseStart = &now
	s.PauseResumeAt = resumeAt
	return nil
}

func (s *Subscription) Resume(cycle BillingCycle) error {
	if err := s.transitionTo(SubscriptionStatusActive); err != nil {
		return err
	}
	now := time.Now().UTC()
	s.PauseEnd = &now
	s.CurrentCycle = cycle
	return nil
}

func (s *Subscription) Cancel(reason CancellationReason, immediate bool) error {
	if s.Status.IsTerminal() {
		return ErrSubscriptionAlreadyCanceled
	}

	now := time.Now().UTC()

	if immediate {
		if err := s.transitionTo(SubscriptionStatusCanceled); err != nil {
			return err
		}
		s.CanceledAt = &now
	} else {
		s.CancelAt = &s.CurrentCycle.EndDate
	}

	s.CancellationReason = &reason
	return nil
}

func (s *Subscription) Expire() error {
	return s.transitionTo(SubscriptionStatusExpired)
}

func (s *Subscription) AddItem(item SubscriptionItem) {
	item.ID = uuid.New()
	now := time.Now().UTC()
	item.CreatedAt = now
	item.UpdatedAt = now
	s.Items = append(s.Items, item)
	s.UpdatedAt = now
	s.Version++
}

func (s *Subscription) RemoveItem(itemID uuid.UUID) bool {
	for i, item := range s.Items {
		if item.ID == itemID {
			s.Items = append(s.Items[:i], s.Items[i+1:]...)
			s.UpdatedAt = time.Now().UTC()
			s.Version++
			return true
		}
	}
	return false
}

func (s *Subscription) TotalAmount() int64 {
	var total int64
	for _, item := range s.Items {
		total += item.TotalAmount()
	}
	return total
}

func (s *Subscription) SetTrial(start, end time.Time) {
	s.TrialStart = &start
	s.TrialEnd = &end
	s.UpdatedAt = time.Now().UTC()
	s.Version++
}

func (s *Subscription) IsInTrial() bool {
	if s.TrialStart == nil || s.TrialEnd == nil {
		return false
	}
	now := time.Now().UTC()
	return now.After(*s.TrialStart) && now.Before(*s.TrialEnd)
}

func (s *Subscription) HasTrialEnded() bool {
	if s.TrialEnd == nil {
		return false
	}
	return time.Now().UTC().After(*s.TrialEnd)
}

func (s *Subscription) IsScheduledForCancellation() bool {
	return s.CancelAt != nil
}

func (s *Subscription) ShouldRetryPayment(maxRetries int) bool {
	if s.Status != SubscriptionStatusPastDue {
		return false
	}
	return s.FailedPaymentCount < maxRetries
}

func (s *Subscription) SetPaymentMethod(paymentMethodID uuid.UUID) {
	s.PaymentMethodID = &paymentMethodID
	s.UpdatedAt = time.Now().UTC()
	s.Version++
}
