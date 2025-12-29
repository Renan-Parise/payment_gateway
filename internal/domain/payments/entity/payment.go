package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusCreated   PaymentStatus = "created"
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusSucceeded PaymentStatus = "succeeded"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusCanceled  PaymentStatus = "canceled"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

func (s PaymentStatus) IsTerminal() bool {
	return s == PaymentStatusSucceeded ||
		s == PaymentStatusFailed ||
		s == PaymentStatusCanceled ||
		s == PaymentStatusRefunded
}

func (s PaymentStatus) String() string {
	return string(s)
}

type PaymentType string

const (
	PaymentTypeOneTime      PaymentType = "one_time"
	PaymentTypeRecurring    PaymentType = "recurring"
	PaymentTypeSubscription PaymentType = "subscription"
)

type Currency string

const (
	CurrencyBRL Currency = "BRL"
	CurrencyUSD Currency = "USD"
	CurrencyEUR Currency = "EUR"
)

var (
	ErrInvalidStateTransition = errors.New("invalid payment state transition")
	ErrPaymentNotFound        = errors.New("payment not found")
	ErrPaymentAlreadyExists   = errors.New("payment already exists")
	ErrInvalidPaymentAmount   = errors.New("payment amount must be positive")
	ErrInvalidCurrency        = errors.New("invalid currency code")
	ErrIdempotencyConflict    = errors.New("idempotency key conflict")
)

type Money struct {
	Amount   int64    `json:"amount"`
	Currency Currency `json:"currency"`
}

func NewMoney(amount int64, currency Currency) (Money, error) {
	if amount < 0 {
		return Money{}, ErrInvalidPaymentAmount
	}
	if currency == "" {
		return Money{}, ErrInvalidCurrency
	}
	return Money{Amount: amount, Currency: currency}, nil
}

func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, errors.New("cannot add money with different currencies")
	}
	return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}, nil
}

func (m Money) IsZero() bool {
	return m.Amount == 0
}

type ProviderReference struct {
	ProviderName      string `json:"provider_name"`
	ProviderPaymentID string `json:"provider_payment_id"`
	ProviderMetadata  []byte `json:"provider_metadata,omitempty"`
}

type Payment struct {
	ID              uuid.UUID          `json:"id"`
	IdempotencyKey  string             `json:"idempotency_key"`
	ExternalID      string             `json:"external_id"`
	CustomerID      uuid.UUID          `json:"customer_id"`
	SubscriptionID  *uuid.UUID         `json:"subscription_id,omitempty"`
	Type            PaymentType        `json:"type"`
	Amount          Money              `json:"amount"`
	Description     string             `json:"description,omitempty"`
	PaymentMethodID *uuid.UUID         `json:"payment_method_id,omitempty"`
	Status          PaymentStatus      `json:"status"`
	FailureCode     string             `json:"failure_code,omitempty"`
	FailureMessage  string             `json:"failure_message,omitempty"`
	ProviderRef     *ProviderReference `json:"-"`
	RefundedAmount  Money              `json:"refunded_amount"`
	RefundedAt      *time.Time         `json:"refunded_at,omitempty"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
	ExpiresAt       *time.Time         `json:"expires_at,omitempty"`
	Version         int64              `json:"version"`
}

func NewPayment(
	customerID uuid.UUID,
	amount Money,
	paymentType PaymentType,
	idempotencyKey string,
) (*Payment, error) {
	if amount.Amount <= 0 {
		return nil, ErrInvalidPaymentAmount
	}

	now := time.Now().UTC()
	id := uuid.New()

	return &Payment{
		ID:             id,
		IdempotencyKey: idempotencyKey,
		ExternalID:     generateExternalID(id),
		CustomerID:     customerID,
		Type:           paymentType,
		Amount:         amount,
		Status:         PaymentStatusCreated,
		RefundedAmount: Money{Amount: 0, Currency: amount.Currency},
		CreatedAt:      now,
		UpdatedAt:      now,
		Version:        1,
	}, nil
}

var allowedTransitions = map[PaymentStatus][]PaymentStatus{
	PaymentStatusCreated:   {PaymentStatusPending, PaymentStatusCanceled},
	PaymentStatusPending:   {PaymentStatusSucceeded, PaymentStatusFailed, PaymentStatusCanceled},
	PaymentStatusSucceeded: {PaymentStatusRefunded},
	PaymentStatusFailed:    {},
	PaymentStatusCanceled:  {},
	PaymentStatusRefunded:  {},
}

func (p *Payment) CanTransitionTo(newStatus PaymentStatus) bool {
	allowed, ok := allowedTransitions[p.Status]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == newStatus {
			return true
		}
	}
	return false
}

func (p *Payment) transitionTo(newStatus PaymentStatus) error {
	if !p.CanTransitionTo(newStatus) {
		return ErrInvalidStateTransition
	}
	p.Status = newStatus
	p.UpdatedAt = time.Now().UTC()
	p.Version++
	return nil
}

func (p *Payment) MarkPending(providerRef ProviderReference) error {
	if err := p.transitionTo(PaymentStatusPending); err != nil {
		return err
	}
	p.ProviderRef = &providerRef
	return nil
}

func (p *Payment) MarkSucceeded() error {
	return p.transitionTo(PaymentStatusSucceeded)
}

func (p *Payment) MarkFailed(code, message string) error {
	if err := p.transitionTo(PaymentStatusFailed); err != nil {
		return err
	}
	p.FailureCode = code
	p.FailureMessage = message
	return nil
}

func (p *Payment) MarkCanceled() error {
	return p.transitionTo(PaymentStatusCanceled)
}

func (p *Payment) MarkRefunded(refundedAmount Money) error {
	if err := p.transitionTo(PaymentStatusRefunded); err != nil {
		return err
	}
	now := time.Now().UTC()
	p.RefundedAmount = refundedAmount
	p.RefundedAt = &now
	return nil
}

func generateExternalID(id uuid.UUID) string {
	return "pay_" + id.String()[:8]
}

func (p *Payment) IsExpired() bool {
	if p.ExpiresAt == nil {
		return false
	}
	return time.Now().UTC().After(*p.ExpiresAt)
}

func (p *Payment) SetExpiration(expiresAt time.Time) {
	p.ExpiresAt = &expiresAt
	p.UpdatedAt = time.Now().UTC()
}

func (p *Payment) LinkSubscription(subscriptionID uuid.UUID) {
	p.SubscriptionID = &subscriptionID
	p.UpdatedAt = time.Now().UTC()
}
