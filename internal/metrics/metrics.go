package metrics

import (
	"context"
	"time"
)

type MetricsRecorder interface {
	Counter(ctx context.Context, name string, value int64, tags map[string]string)
	Gauge(ctx context.Context, name string, value float64, tags map[string]string)
	Histogram(ctx context.Context, name string, value float64, tags map[string]string)
	Timer(ctx context.Context, name string, duration time.Duration, tags map[string]string)
}

type PaymentMetrics interface {
	RecordPaymentCreated(ctx context.Context, provider, paymentType, currency string)
	RecordPaymentProcessed(ctx context.Context, provider, paymentType, currency, status string, duration time.Duration)
	RecordPaymentAmount(ctx context.Context, provider, currency string, amountCents int64)
	RecordPaymentError(ctx context.Context, provider, paymentType, errorCode string)
	RecordRefundCreated(ctx context.Context, provider, reason, currency string, amountCents int64)
}

type SubscriptionMetrics interface {
	RecordSubscriptionCreated(ctx context.Context, provider, planID, interval string)
	RecordSubscriptionActivated(ctx context.Context, provider, planID string)
	RecordSubscriptionCanceled(ctx context.Context, provider, planID, reason string)
	RecordSubscriptionRenewed(ctx context.Context, provider, planID string)
	RecordSubscriptionPastDue(ctx context.Context, provider, planID string)
	RecordMRR(ctx context.Context, currency string, amountCents int64)
	RecordActiveSubscriptions(ctx context.Context, provider, planID string, count int64)
}

type ProviderMetrics interface {
	RecordProviderRequest(ctx context.Context, provider, operation string, duration time.Duration, success bool)
	RecordProviderLatency(ctx context.Context, provider, operation string, duration time.Duration)
	RecordProviderError(ctx context.Context, provider, operation, errorType string)
	RecordProviderRateLimit(ctx context.Context, provider string)
}

type WebhookMetrics interface {
	RecordWebhookReceived(ctx context.Context, provider, eventType string)
	RecordWebhookProcessed(ctx context.Context, provider, eventType string, duration time.Duration, success bool)
	RecordWebhookError(ctx context.Context, provider, eventType, errorType string)
	RecordWebhookDuplicate(ctx context.Context, provider, eventType string)
	RecordOutboundWebhook(ctx context.Context, eventType string, success bool, attempt int)
}

const (
	MetricPaymentsCreated        = "payments.created"
	MetricPaymentsProcessed      = "payments.processed"
	MetricPaymentsAmount         = "payments.amount"
	MetricPaymentsErrors         = "payments.errors"
	MetricRefundsCreated         = "refunds.created"
	MetricSubscriptionsCreated   = "subscriptions.created"
	MetricSubscriptionsActivated = "subscriptions.activated"
	MetricSubscriptionsCanceled  = "subscriptions.canceled"
	MetricSubscriptionsRenewed   = "subscriptions.renewed"
	MetricSubscriptionsPastDue   = "subscriptions.past_due"
	MetricSubscriptionsActive    = "subscriptions.active"
	MetricMRR                    = "subscriptions.mrr"
	MetricProviderRequests       = "provider.requests"
	MetricProviderLatency        = "provider.latency"
	MetricProviderErrors         = "provider.errors"
	MetricProviderRateLimit      = "provider.rate_limit"
	MetricWebhooksReceived       = "webhooks.received"
	MetricWebhooksProcessed      = "webhooks.processed"
	MetricWebhooksErrors         = "webhooks.errors"
	MetricWebhooksDuplicates     = "webhooks.duplicates"
	MetricWebhooksOutbound       = "webhooks.outbound"
)

const (
	TagProvider    = "provider"
	TagPaymentType = "payment_type"
	TagCurrency    = "currency"
	TagStatus      = "status"
	TagOperation   = "operation"
	TagEventType   = "event_type"
	TagErrorCode   = "error_code"
	TagErrorType   = "error_type"
	TagPlanID      = "plan_id"
	TagInterval    = "interval"
	TagReason      = "reason"
	TagSuccess     = "success"
	TagAttempt     = "attempt"
)

type GatewayMetrics interface {
	MetricsRecorder
	PaymentMetrics
	SubscriptionMetrics
	ProviderMetrics
	WebhookMetrics
}

var LatencyBuckets = []float64{
	0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0,
}

var AmountBuckets = []float64{
	100, 500, 1000, 2500, 5000, 10000, 25000, 50000, 100000, 250000, 500000, 1000000,
}
