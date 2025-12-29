package providers

import (
	"errors"
	"sync"
)

var (
	ErrProviderAlreadyRegistered = errors.New("provider already registered")
	ErrNoDefaultProvider         = errors.New("no default provider configured")
)

type ProviderFactory interface {
	Register(provider PaymentProvider) error
	Get(name string) (PaymentProvider, error)
	GetDefault() (PaymentProvider, error)
	SetDefault(name string) error
	List() []string
	Supports(name string, check func(ProviderCapabilities) bool) bool
}

type providerFactory struct {
	mu          sync.RWMutex
	providers   map[string]PaymentProvider
	defaultName string
}

func NewProviderFactory() ProviderFactory {
	return &providerFactory{
		providers: make(map[string]PaymentProvider),
	}
}

func (f *providerFactory) Register(provider PaymentProvider) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	name := provider.Name()
	if _, exists := f.providers[name]; exists {
		return ErrProviderAlreadyRegistered
	}

	f.providers[name] = provider

	if len(f.providers) == 1 {
		f.defaultName = name
	}

	return nil
}

func (f *providerFactory) Get(name string) (PaymentProvider, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	provider, exists := f.providers[name]
	if !exists {
		return nil, ErrProviderNotFound
	}

	return provider, nil
}

func (f *providerFactory) GetDefault() (PaymentProvider, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	if f.defaultName == "" {
		return nil, ErrNoDefaultProvider
	}

	provider, exists := f.providers[f.defaultName]
	if !exists {
		return nil, ErrNoDefaultProvider
	}

	return provider, nil
}

func (f *providerFactory) SetDefault(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if _, exists := f.providers[name]; !exists {
		return ErrProviderNotFound
	}

	f.defaultName = name
	return nil
}

func (f *providerFactory) List() []string {
	f.mu.RLock()
	defer f.mu.RUnlock()

	names := make([]string, 0, len(f.providers))
	for name := range f.providers {
		names = append(names, name)
	}
	return names
}

func (f *providerFactory) Supports(name string, check func(ProviderCapabilities) bool) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()

	provider, exists := f.providers[name]
	if !exists {
		return false
	}

	return check(provider.Capabilities())
}

type ProviderSelector interface {
	Select(ctx SelectionContext) (PaymentProvider, error)
}

type SelectionContext struct {
	Currency          string
	PaymentMethod     string
	Amount            int64
	CustomerCountry   string
	PreferredProvider *string
}

type DefaultProviderSelector struct {
	factory ProviderFactory
}

func NewDefaultProviderSelector(factory ProviderFactory) ProviderSelector {
	return &DefaultProviderSelector{factory: factory}
}

func (s *DefaultProviderSelector) Select(ctx SelectionContext) (PaymentProvider, error) {
	if ctx.PreferredProvider != nil && *ctx.PreferredProvider != "" {
		provider, err := s.factory.Get(*ctx.PreferredProvider)
		if err == nil {
			return provider, nil
		}
	}

	providers := s.factory.List()
	for _, name := range providers {
		if s.factory.Supports(name, func(caps ProviderCapabilities) bool {
			return s.supportsPaymentMethod(caps, ctx.PaymentMethod) &&
				s.supportsCurrency(caps, ctx.Currency)
		}) {
			return s.factory.Get(name)
		}
	}

	return s.factory.GetDefault()
}

func (s *DefaultProviderSelector) supportsPaymentMethod(caps ProviderCapabilities, method string) bool {
	switch method {
	case "credit_card", "debit_card":
		return caps.SupportsCards
	case "pix":
		return caps.SupportsPix
	case "bank_slip":
		return caps.SupportsBankSlip
	case "bank_transfer":
		return caps.SupportsBankTransfer
	case "wallet":
		return caps.SupportsWallet
	default:
		return true
	}
}

func (s *DefaultProviderSelector) supportsCurrency(caps ProviderCapabilities, currency string) bool {
	if len(caps.SupportedCurrencies) == 0 {
		return true
	}
	for _, c := range caps.SupportedCurrencies {
		if c == currency {
			return true
		}
	}
	return false
}
