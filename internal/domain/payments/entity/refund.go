package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type RefundStatus string

const (
	RefundStatusPending   RefundStatus = "pending"
	RefundStatusSucceeded RefundStatus = "succeeded"
	RefundStatusFailed    RefundStatus = "failed"
	RefundStatusCanceled  RefundStatus = "canceled"
)

type RefundReason string

const (
	RefundReasonRequestedByCustomer RefundReason = "requested_by_customer"
	RefundReasonDuplicate           RefundReason = "duplicate"
	RefundReasonFraudulent          RefundReason = "fraudulent"
	RefundReasonServiceNotProvided  RefundReason = "service_not_provided"
	RefundReasonOther               RefundReason = "other"
)

var (
	ErrRefundNotFound           = errors.New("refund not found")
	ErrRefundAmountExceedsLimit = errors.New("refund amount exceeds remaining refundable amount")
	ErrPaymentNotRefundable     = errors.New("payment is not in a refundable state")
	ErrInvalidRefundTransition  = errors.New("invalid refund state transition")
)

type Refund struct {
	ID             uuid.UUID          `json:"id"`
	ExternalID     string             `json:"external_id"`
	IdempotencyKey string             `json:"idempotency_key"`
	PaymentID      uuid.UUID          `json:"payment_id"`
	CustomerID     uuid.UUID          `json:"customer_id"`
	Amount         Money              `json:"amount"`
	Reason         RefundReason       `json:"reason"`
	Notes          string             `json:"notes,omitempty"`
	Status         RefundStatus       `json:"status"`
	FailureCode    string             `json:"failure_code,omitempty"`
	FailureMessage string             `json:"failure_message,omitempty"`
	ProviderRef    *ProviderReference `json:"-"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`

	Version int64 `json:"version"`
}

func NewRefund(
	paymentID uuid.UUID,
	customerID uuid.UUID,
	amount Money,
	reason RefundReason,
	idempotencyKey string,
) (*Refund, error) {
	if amount.Amount <= 0 {
		return nil, ErrInvalidPaymentAmount
	}

	id := uuid.New()
	now := time.Now().UTC()

	return &Refund{
		ID:             id,
		ExternalID:     "ref_" + id.String()[:8],
		IdempotencyKey: idempotencyKey,
		PaymentID:      paymentID,
		CustomerID:     customerID,
		Amount:         amount,
		Reason:         reason,
		Status:         RefundStatusPending,
		CreatedAt:      now,
		UpdatedAt:      now,
		Version:        1,
	}, nil
}

func (r *Refund) CanTransitionTo(newStatus RefundStatus) bool {
	if r.Status != RefundStatusPending {
		return false
	}
	return newStatus == RefundStatusSucceeded ||
		newStatus == RefundStatusFailed ||
		newStatus == RefundStatusCanceled
}

func (r *Refund) transitionTo(newStatus RefundStatus) error {
	if !r.CanTransitionTo(newStatus) {
		return ErrInvalidRefundTransition
	}
	r.Status = newStatus
	r.UpdatedAt = time.Now().UTC()
	r.Version++
	return nil
}

func (r *Refund) MarkSucceeded(providerRef ProviderReference) error {
	if err := r.transitionTo(RefundStatusSucceeded); err != nil {
		return err
	}
	r.ProviderRef = &providerRef
	return nil
}

func (r *Refund) MarkFailed(code, message string) error {
	if err := r.transitionTo(RefundStatusFailed); err != nil {
		return err
	}
	r.FailureCode = code
	r.FailureMessage = message
	return nil
}

func (r *Refund) MarkCanceled() error {
	return r.transitionTo(RefundStatusCanceled)
}

func (r *Refund) IsTerminal() bool {
	return r.Status == RefundStatusSucceeded ||
		r.Status == RefundStatusFailed ||
		r.Status == RefundStatusCanceled
}
