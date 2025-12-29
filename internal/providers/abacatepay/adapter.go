package abacatepay

import (
	"context"

	"payment_gateway/internal/providers"
)

const (
	ProviderName = "abacatepay"
)

type AbacatePayProvider struct {
}

func NewAbacatePayProvider() *AbacatePayProvider {
	return &AbacatePayProvider{}
}

func (p *AbacatePayProvider) Name() string {
	return ProviderName
}

func (p *AbacatePayProvider) Capabilities() providers.ProviderCapabilities {
	return providers.ProviderCapabilities{
		SupportsCards:          true,
		SupportsPix:            true,
		SupportsBankSlip:       true,
		SupportsBankTransfer:   false,
		SupportsWallet:         false,
		SupportsSubscriptions:  true,
		SupportsRefunds:        true,
		SupportsPartialRefunds: true,
		SupportsPreAuth:        true,
		SupportsCapture:        true,
		SupportsWebhooks:       true,
		WebhookSignature:       "hmac-sha256",
		SupportedCurrencies:    []string{"BRL"},
	}
}

func (p *AbacatePayProvider) CreateCustomer(ctx context.Context, req providers.CreateCustomerRequest) (*providers.CustomerResult, error) {
	// TODO: Implement actual API call
	// 1. Map request to Abacate Pay format
	// 2. Make HTTP request to Abacate Pay API
	// 3. Map response back to normalized format
	// 4. Handle errors and map to ProviderError

	return &providers.CustomerResult{
		ProviderCustomerID: "abacate_cus_placeholder",
		Metadata:           make(map[string]string),
	}, nil
}

func (p *AbacatePayProvider) UpdateCustomer(ctx context.Context, providerCustomerID string, req providers.UpdateCustomerRequest) error {
	// TODO: Implement actual API call
	return nil
}

func (p *AbacatePayProvider) DeleteCustomer(ctx context.Context, providerCustomerID string) error {
	// TODO: Implement actual API call
	return nil
}

func (p *AbacatePayProvider) AttachPaymentMethod(ctx context.Context, req providers.AttachPaymentMethodRequest) (*providers.PaymentMethodResult, error) {
	// TODO: Implement actual API call
	return &providers.PaymentMethodResult{
		ProviderPaymentMethodID: "abacate_pm_placeholder",
		Type:                    req.Type,
		Metadata:                make(map[string]string),
	}, nil
}

func (p *AbacatePayProvider) DetachPaymentMethod(ctx context.Context, providerPaymentMethodID string) error {
	// TODO: Implement actual API call
	return nil
}

func (p *AbacatePayProvider) CreatePayment(ctx context.Context, req providers.CreatePaymentRequest) (*providers.PaymentResult, error) {
	// TODO: Implement actual API call
	// This would:
	// 1. Build Abacate Pay payment request
	// 2. Include idempotency key in headers
	// 3. Make HTTP POST to create payment
	// 4. Return checkout URL, QR code, or other payment data

	return &providers.PaymentResult{
		ProviderPaymentID: "abacate_pay_placeholder",
		Status:            providers.ProviderPaymentStatusPending,
		Amount:            req.Amount,
		Currency:          req.Currency,
		CheckoutURL:       "https://checkout.abacatepay.com/placeholder",
		Metadata:          make(map[string]string),
	}, nil
}

func (p *AbacatePayProvider) GetPayment(ctx context.Context, providerPaymentID string) (*providers.PaymentResult, error) {
	// TODO: Implement actual API call
	return &providers.PaymentResult{
		ProviderPaymentID: providerPaymentID,
		Status:            providers.ProviderPaymentStatusPending,
		Metadata:          make(map[string]string),
	}, nil
}

func (p *AbacatePayProvider) CancelPayment(ctx context.Context, providerPaymentID string, idempotencyKey string) error {
	// TODO: Implement actual API call
	return nil
}

func (p *AbacatePayProvider) CapturePayment(ctx context.Context, providerPaymentID string, amount int64, idempotencyKey string) (*providers.PaymentResult, error) {
	// TODO: Implement actual API call
	return &providers.PaymentResult{
		ProviderPaymentID: providerPaymentID,
		Status:            providers.ProviderPaymentStatusSucceeded,
		Amount:            amount,
		Metadata:          make(map[string]string),
	}, nil
}

func (p *AbacatePayProvider) CreateRefund(ctx context.Context, req providers.CreateRefundRequest) (*providers.RefundResult, error) {
	// TODO: Implement actual API call
	return &providers.RefundResult{
		ProviderRefundID: "abacate_ref_placeholder",
		Status:           providers.ProviderRefundStatusPending,
		Metadata:         make(map[string]string),
	}, nil
}

func (p *AbacatePayProvider) GetRefund(ctx context.Context, providerRefundID string) (*providers.RefundResult, error) {
	// TODO: Implement actual API call
	return &providers.RefundResult{
		ProviderRefundID: providerRefundID,
		Status:           providers.ProviderRefundStatusPending,
		Metadata:         make(map[string]string),
	}, nil
}

func (p *AbacatePayProvider) CreateSubscription(ctx context.Context, req providers.CreateSubscriptionRequest) (*providers.SubscriptionResult, error) {
	// TODO: Implement actual API call
	return &providers.SubscriptionResult{
		ProviderSubscriptionID: "abacate_sub_placeholder",
		Status:                 providers.ProviderSubscriptionStatusActive,
		Metadata:               make(map[string]string),
	}, nil
}

func (p *AbacatePayProvider) UpdateSubscription(ctx context.Context, providerSubscriptionID string, req providers.UpdateSubscriptionRequest) (*providers.SubscriptionResult, error) {
	// TODO: Implement actual API call
	return &providers.SubscriptionResult{
		ProviderSubscriptionID: providerSubscriptionID,
		Status:                 providers.ProviderSubscriptionStatusActive,
		Metadata:               make(map[string]string),
	}, nil
}

func (p *AbacatePayProvider) CancelSubscription(ctx context.Context, providerSubscriptionID string, immediate bool) error {
	// TODO: Implement actual API call
	return nil
}

func (p *AbacatePayProvider) PauseSubscription(ctx context.Context, providerSubscriptionID string) error {
	// TODO: Implement actual API call
	return nil
}

func (p *AbacatePayProvider) ResumeSubscription(ctx context.Context, providerSubscriptionID string) error {
	// TODO: Implement actual API call
	return nil
}

func (p *AbacatePayProvider) VerifyWebhook(ctx context.Context, payload []byte, signature string, timestamp string) error {
	// TODO: Implement actual signature verification
	// This would:
	// 1. Reconstruct the signed payload (typically timestamp + payload)
	// 2. Compute HMAC-SHA256 using webhook secret
	// 3. Compare with provided signature
	// 4. Check timestamp to prevent replay attacks

	return nil
}

func (p *AbacatePayProvider) NormalizeWebhook(ctx context.Context, payload []byte) (*providers.NormalizedWebhookEvent, error) {
	// TODO: Implement actual webhook parsing
	// This would:
	// 1. Parse Abacate Pay webhook JSON
	// 2. Map event type to canonical WebhookEventType
	// 3. Extract relevant IDs and status
	// 4. Return normalized event

	return &providers.NormalizedWebhookEvent{
		EventID:      "abacate_evt_placeholder",
		EventType:    providers.WebhookEventUnknown,
		ProviderName: ProviderName,
		RawPayload:   payload,
	}, nil
}

var _ providers.PaymentProvider = (*AbacatePayProvider)(nil)
