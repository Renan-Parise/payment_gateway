package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type CustomerType string

const (
	CustomerTypeIndividual   CustomerType = "individual"
	CustomerTypeOrganization CustomerType = "organization"
)

type CustomerStatus string

const (
	CustomerStatusActive    CustomerStatus = "active"
	CustomerStatusSuspended CustomerStatus = "suspended"
	CustomerStatusArchived  CustomerStatus = "archived"
)

var (
	ErrCustomerNotFound      = errors.New("customer not found")
	ErrCustomerAlreadyExists = errors.New("customer already exists")
	ErrCustomerSuspended     = errors.New("customer is suspended")
	ErrInvalidCustomerData   = errors.New("invalid customer data")
)

type TaxInfo struct {
	TaxID     string `json:"tax_id,omitempty"`
	TaxIDType string `json:"tax_id_type,omitempty"`
	TaxExempt bool   `json:"tax_exempt"`
	TaxRegion string `json:"tax_region,omitempty"`
}

type BillingDetails struct {
	Email   string   `json:"email" validate:"required,email"`
	Name    string   `json:"name" validate:"required"`
	Phone   string   `json:"phone,omitempty"`
	Address *Address `json:"address,omitempty"`
}

type Address struct {
	Line1      string `json:"line1"`
	Line2      string `json:"line2,omitempty"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

type Customer struct {
	ID             uuid.UUID      `json:"id"`
	ExternalID     string         `json:"external_id"`
	SourceType     string         `json:"source_type"`
	SourceID       string         `json:"source_id"`
	Type           CustomerType   `json:"type"`
	Status         CustomerStatus `json:"status"`
	BillingDetails BillingDetails `json:"billing_details"`
	TaxInfo        *TaxInfo       `json:"tax_info,omitempty"`

	DefaultCurrency string `json:"default_currency"`

	ProviderRefs map[string]CustomerProviderRef `json:"-"`

	Metadata map[string]string `json:"metadata,omitempty"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`

	Version int64 `json:"version"`
}

type CustomerProviderRef struct {
	ProviderName       string `json:"provider_name"`
	ProviderCustomerID string `json:"provider_customer_id"`
	CreatedAt          int64  `json:"created_at"`
}

func NewCustomer(
	sourceType string,
	sourceID string,
	customerType CustomerType,
	billing BillingDetails,
	defaultCurrency string,
) (*Customer, error) {
	if billing.Email == "" || billing.Name == "" {
		return nil, ErrInvalidCustomerData
	}

	id := uuid.New()
	now := time.Now().UTC()

	return &Customer{
		ID:              id,
		ExternalID:      "cus_" + id.String()[:8],
		SourceType:      sourceType,
		SourceID:        sourceID,
		Type:            customerType,
		Status:          CustomerStatusActive,
		BillingDetails:  billing,
		DefaultCurrency: defaultCurrency,
		ProviderRefs:    make(map[string]CustomerProviderRef),
		Metadata:        make(map[string]string),
		CreatedAt:       now,
		UpdatedAt:       now,
		Version:         1,
	}, nil
}

func (c *Customer) UpdateBillingDetails(billing BillingDetails) error {
	if billing.Email == "" || billing.Name == "" {
		return ErrInvalidCustomerData
	}
	c.BillingDetails = billing
	c.UpdatedAt = time.Now().UTC()
	c.Version++
	return nil
}

func (c *Customer) UpdateTaxInfo(taxInfo TaxInfo) {
	c.TaxInfo = &taxInfo
	c.UpdatedAt = time.Now().UTC()
	c.Version++
}

func (c *Customer) Suspend() {
	c.Status = CustomerStatusSuspended
	c.UpdatedAt = time.Now().UTC()
	c.Version++
}

func (c *Customer) Reactivate() {
	c.Status = CustomerStatusActive
	c.UpdatedAt = time.Now().UTC()
	c.Version++
}

func (c *Customer) Archive() {
	now := time.Now().UTC()
	c.Status = CustomerStatusArchived
	c.DeletedAt = &now
	c.UpdatedAt = now
	c.Version++
}

func (c *Customer) IsActive() bool {
	return c.Status == CustomerStatusActive && c.DeletedAt == nil
}

func (c *Customer) IsSuspended() bool {
	return c.Status == CustomerStatusSuspended
}

func (c *Customer) AddProviderRef(providerName, providerCustomerID string) {
	if c.ProviderRefs == nil {
		c.ProviderRefs = make(map[string]CustomerProviderRef)
	}
	c.ProviderRefs[providerName] = CustomerProviderRef{
		ProviderName:       providerName,
		ProviderCustomerID: providerCustomerID,
		CreatedAt:          time.Now().UTC().Unix(),
	}
	c.UpdatedAt = time.Now().UTC()
	c.Version++
}

func (c *Customer) GetProviderRef(providerName string) (CustomerProviderRef, bool) {
	ref, ok := c.ProviderRefs[providerName]
	return ref, ok
}

func (c *Customer) SetMetadata(key, value string) {
	if c.Metadata == nil {
		c.Metadata = make(map[string]string)
	}
	c.Metadata[key] = value
	c.UpdatedAt = time.Now().UTC()
	c.Version++
}
