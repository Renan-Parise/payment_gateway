package service

import (
	"context"

	"payment_gateway/internal/domain/customers/entity"
)

type CustomerService interface {
	CreateCustomer(ctx context.Context, req CreateCustomerRequest) (*entity.Customer, error)
	GetCustomer(ctx context.Context, externalID string) (*entity.Customer, error)
	GetCustomerBySource(ctx context.Context, sourceType, sourceID string) (*entity.Customer, error)
	UpdateCustomer(ctx context.Context, externalID string, req UpdateCustomerRequest) (*entity.Customer, error)
	SuspendCustomer(ctx context.Context, externalID string) error
	ReactivateCustomer(ctx context.Context, externalID string) error
	ArchiveCustomer(ctx context.Context, externalID string) error
	ListCustomers(ctx context.Context, opts ListCustomersOptions) (*CustomerListResult, error)
	SyncFromSource(ctx context.Context, req SyncCustomerRequest) (*entity.Customer, error)
}

type CreateCustomerRequest struct {
	SourceType      string            `json:"source_type" validate:"required"`
	SourceID        string            `json:"source_id" validate:"required"`
	Type            string            `json:"type" validate:"required,oneof=individual organization"`
	Email           string            `json:"email" validate:"required,email"`
	Name            string            `json:"name" validate:"required"`
	Phone           string            `json:"phone,omitempty"`
	Address         *entity.Address   `json:"address,omitempty"`
	TaxID           string            `json:"tax_id,omitempty"`
	TaxIDType       string            `json:"tax_id_type,omitempty"`
	TaxExempt       bool              `json:"tax_exempt"`
	DefaultCurrency string            `json:"default_currency" validate:"required,len=3"`
	Metadata        map[string]string `json:"metadata,omitempty"`
}

type UpdateCustomerRequest struct {
	Email    *string           `json:"email,omitempty" validate:"omitempty,email"`
	Name     *string           `json:"name,omitempty"`
	Phone    *string           `json:"phone,omitempty"`
	Address  *entity.Address   `json:"address,omitempty"`
	TaxInfo  *entity.TaxInfo   `json:"tax_info,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

type SyncCustomerRequest struct {
	SourceType      string            `json:"source_type" validate:"required"`
	SourceID        string            `json:"source_id" validate:"required"`
	Type            string            `json:"type" validate:"required"`
	Email           string            `json:"email" validate:"required,email"`
	Name            string            `json:"name" validate:"required"`
	Phone           string            `json:"phone,omitempty"`
	Address         *entity.Address   `json:"address,omitempty"`
	DefaultCurrency string            `json:"default_currency" validate:"required"`
	Metadata        map[string]string `json:"metadata,omitempty"`
}

type ListCustomersOptions struct {
	Limit       int     `json:"limit"`
	Offset      int     `json:"offset"`
	Status      *string `json:"status,omitempty"`
	Type        *string `json:"type,omitempty"`
	SearchEmail *string `json:"search_email,omitempty"`
}

type CustomerListResult struct {
	Customers  []*entity.Customer `json:"customers"`
	TotalCount int64              `json:"total_count"`
	HasMore    bool               `json:"has_more"`
}
