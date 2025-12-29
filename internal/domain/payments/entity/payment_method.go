package entity

import (
	"time"

	"github.com/google/uuid"
)

type PaymentMethodType string

const (
	PaymentMethodTypeCreditCard   PaymentMethodType = "credit_card"
	PaymentMethodTypeDebitCard    PaymentMethodType = "debit_card"
	PaymentMethodTypeBankSlip     PaymentMethodType = "bank_slip"
	PaymentMethodTypePix          PaymentMethodType = "pix"
	PaymentMethodTypeBankTransfer PaymentMethodType = "bank_transfer"
	PaymentMethodTypeWallet       PaymentMethodType = "wallet"
)

type PaymentMethodStatus string

const (
	PaymentMethodStatusActive   PaymentMethodStatus = "active"
	PaymentMethodStatusInactive PaymentMethodStatus = "inactive"
	PaymentMethodStatusExpired  PaymentMethodStatus = "expired"
)

type CardDetails struct {
	Last4       string `json:"last4"`
	Brand       string `json:"brand"`
	ExpiryMonth int    `json:"expiry_month"`
	ExpiryYear  int    `json:"expiry_year"`
	Fingerprint string `json:"fingerprint"`
}

func (c *CardDetails) IsExpired() bool {
	now := time.Now().UTC()
	expiryTime := time.Date(c.ExpiryYear, time.Month(c.ExpiryMonth)+1, 0, 23, 59, 59, 0, time.UTC)
	return now.After(expiryTime)
}

type PixDetails struct {
	KeyType string `json:"key_type"`
	KeyHint string `json:"key_hint"`
}

type BankSlipDetails struct {
	BarcodeNumber string     `json:"barcode_number,omitempty"`
	DigitableLine string     `json:"digitable_line,omitempty"`
	DueDate       *time.Time `json:"due_date,omitempty"`
	PDFUrl        string     `json:"pdf_url,omitempty"`
}

type PaymentMethod struct {
	ID              uuid.UUID           `json:"id"`
	ExternalID      string              `json:"external_id"`
	CustomerID      uuid.UUID           `json:"customer_id"`
	Type            PaymentMethodType   `json:"type"`
	Status          PaymentMethodStatus `json:"status"`
	CardDetails     *CardDetails        `json:"card_details,omitempty"`
	PixDetails      *PixDetails         `json:"pix_details,omitempty"`
	BankSlipDetails *BankSlipDetails    `json:"bank_slip_details,omitempty"`
	ProviderRef     *ProviderReference  `json:"-"`
	BillingAddress  *Address            `json:"billing_address,omitempty"`
	IsDefault       bool                `json:"is_default"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
	DeletedAt       *time.Time          `json:"deleted_at,omitempty"`
	Version         int64               `json:"version"`
}

type Address struct {
	Line1      string `json:"line1"`
	Line2      string `json:"line2,omitempty"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

func NewPaymentMethod(
	customerID uuid.UUID,
	methodType PaymentMethodType,
) *PaymentMethod {
	id := uuid.New()
	now := time.Now().UTC()

	return &PaymentMethod{
		ID:         id,
		ExternalID: "pm_" + id.String()[:8],
		CustomerID: customerID,
		Type:       methodType,
		Status:     PaymentMethodStatusActive,
		IsDefault:  false,
		CreatedAt:  now,
		UpdatedAt:  now,
		Version:    1,
	}
}

func (pm *PaymentMethod) Deactivate() {
	pm.Status = PaymentMethodStatusInactive
	pm.UpdatedAt = time.Now().UTC()
	pm.Version++
}

func (pm *PaymentMethod) SetAsDefault() {
	pm.IsDefault = true
	pm.UpdatedAt = time.Now().UTC()
	pm.Version++
}

func (pm *PaymentMethod) UnsetDefault() {
	pm.IsDefault = false
	pm.UpdatedAt = time.Now().UTC()
	pm.Version++
}

func (pm *PaymentMethod) SoftDelete() {
	now := time.Now().UTC()
	pm.DeletedAt = &now
	pm.Status = PaymentMethodStatusInactive
	pm.UpdatedAt = now
	pm.Version++
}

func (pm *PaymentMethod) IsDeleted() bool {
	return pm.DeletedAt != nil
}

func (pm *PaymentMethod) IsActive() bool {
	if pm.IsDeleted() || pm.Status != PaymentMethodStatusActive {
		return false
	}
	if pm.CardDetails != nil && pm.CardDetails.IsExpired() {
		return false
	}
	return true
}
