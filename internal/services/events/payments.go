package events

import (
	"context"
	"encoding/json"

	domainEvents "payment_gateway/internal/events"
	"payment_gateway/internal/services/pubsub"
)

type PaymentEventPublisher struct {
	pubsub pubsub.Publisher
}

func NewPaymentEventPublisher(ps pubsub.Publisher) *PaymentEventPublisher {
	return &PaymentEventPublisher{
		pubsub: ps,
	}
}

func (p *PaymentEventPublisher) PublishPaymentSucceeded(ctx context.Context, event domainEvents.PaymentSucceeded) error {
	return p.publish(ctx, domainEvents.TopicPayments, event)
}

func (p *PaymentEventPublisher) PublishPaymentFailed(ctx context.Context, event domainEvents.PaymentFailed) error {
	return p.publish(ctx, domainEvents.TopicPayments, event)
}

func (p *PaymentEventPublisher) PublishPaymentRefunded(ctx context.Context, event domainEvents.PaymentRefunded) error {
	return p.publish(ctx, domainEvents.TopicPayments, event)
}

func (p *PaymentEventPublisher) PublishSubscriptionActivated(ctx context.Context, event domainEvents.SubscriptionActivated) error {
	return p.publish(ctx, domainEvents.TopicSubscriptions, event)
}

func (p *PaymentEventPublisher) PublishSubscriptionCanceled(ctx context.Context, event domainEvents.SubscriptionCanceled) error {
	return p.publish(ctx, domainEvents.TopicSubscriptions, event)
}

func (p *PaymentEventPublisher) PublishSubscriptionPastDue(ctx context.Context, event domainEvents.SubscriptionPastDue) error {
	return p.publish(ctx, domainEvents.TopicSubscriptions, event)
}

func (p *PaymentEventPublisher) PublishCustomerCreated(ctx context.Context, event domainEvents.CustomerCreated) error {
	return p.publish(ctx, domainEvents.TopicCustomers, event)
}

func (p *PaymentEventPublisher) PublishRefundSucceeded(ctx context.Context, event domainEvents.RefundSucceeded) error {
	return p.publish(ctx, domainEvents.TopicRefunds, event)
}

func (p *PaymentEventPublisher) publish(ctx context.Context, topic string, event interface{}) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.pubsub.Publish(ctx, topic, payload)
}
