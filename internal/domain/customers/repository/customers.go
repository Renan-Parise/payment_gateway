package repository

import (
	"context"

	"github.com/google/uuid"

	"payment_gateway/internal/domain/customers/entity"
)

type CustomerRepository interface {
	Create(ctx context.Context, customer *entity.Customer) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Customer, error)
	GetByExternalID(ctx context.Context, externalID string) (*entity.Customer, error)
	GetBySource(ctx context.Context, sourceType, sourceID string) (*entity.Customer, error)
	GetByProviderRef(ctx context.Context, providerName, providerCustomerID string) (*entity.Customer, error)
	Update(ctx context.Context, customer *entity.Customer) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, opts CustomerListOptions) ([]*entity.Customer, error)
	Count(ctx context.Context, opts CustomerListOptions) (int64, error)
}

type CustomerListOptions struct {
	Limit           int
	Offset          int
	Status          *entity.CustomerStatus
	Type            *entity.CustomerType
	SourceType      *string
	SearchEmail     *string
	IncludeArchived bool
}

func DefaultCustomerListOptions() CustomerListOptions {
	return CustomerListOptions{
		Limit:           20,
		Offset:          0,
		IncludeArchived: false,
	}
}
