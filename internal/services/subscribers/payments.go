package subscribers

import (
	"context"
	"encoding/json"
	"log"

	"payment_gateway/internal/events"
	"payment_gateway/internal/services/pubsub"
)

type PaymentSubscriber struct {
	pubsub pubsub.PubSub
	ctx    context.Context
	cancel context.CancelFunc
}

func NewPaymentSubscriber(ps pubsub.PubSub) *PaymentSubscriber {
	return &PaymentSubscriber{
		pubsub: ps,
	}
}

func (s *PaymentSubscriber) Name() string {
	return "payment_subscriber"
}

func (s *PaymentSubscriber) Start(ctx context.Context) error {
	s.ctx, s.cancel = context.WithCancel(ctx)

	if err := s.pubsub.Subscribe(s.ctx, events.TopicPayments, s.HandlePaymentEvent); err != nil {
		return err
	}

	if err := s.pubsub.Subscribe(s.ctx, events.TopicSubscriptions, s.HandleSubscriptionEvent); err != nil {
		return err
	}

	log.Printf("[%s] Started listening on channels: %s, %s", s.Name(), events.TopicPayments, events.TopicSubscriptions)
	return nil
}

func (s *PaymentSubscriber) Stop() error {
	if s.cancel != nil {
		s.cancel()
	}

	if err := s.pubsub.Unsubscribe(context.Background(), events.TopicPayments); err != nil {
		log.Printf("[%s] Error unsubscribing from %s: %v", s.Name(), events.TopicPayments, err)
	}

	if err := s.pubsub.Unsubscribe(context.Background(), events.TopicSubscriptions); err != nil {
		log.Printf("[%s] Error unsubscribing from %s: %v", s.Name(), events.TopicSubscriptions, err)
	}

	log.Printf("[%s] Stopped", s.Name())
	return nil
}

func (s *PaymentSubscriber) HandlePaymentEvent(ctx context.Context, msg pubsub.Message) error {
	var baseEvent events.BaseEvent
	if err := json.Unmarshal(msg.Payload, &baseEvent); err != nil {
		log.Printf("[%s] Failed to unmarshal payment event: %v", s.Name(), err)
		return err
	}

	log.Printf("[%s] Received payment event: stream=%s, id=%s, type=%s",
		s.Name(), msg.Stream, msg.ID, baseEvent.Type)

	switch baseEvent.Type {
	case "payment.succeeded":
		return s.handlePaymentSucceeded(ctx, msg.Payload)
	case "payment.failed":
		return s.handlePaymentFailed(ctx, msg.Payload)
	case "payment.refunded":
		return s.handlePaymentRefunded(ctx, msg.Payload)
	default:
		log.Printf("[%s] Unhandled payment event type: %s", s.Name(), baseEvent.Type)
	}

	return nil
}

func (s *PaymentSubscriber) HandleSubscriptionEvent(ctx context.Context, msg pubsub.Message) error {
	var baseEvent events.BaseEvent
	if err := json.Unmarshal(msg.Payload, &baseEvent); err != nil {
		log.Printf("[%s] Failed to unmarshal subscription event: %v", s.Name(), err)
		return err
	}

	log.Printf("[%s] Received subscription event: stream=%s, id=%s, type=%s",
		s.Name(), msg.Stream, msg.ID, baseEvent.Type)

	switch baseEvent.Type {
	case "subscription.activated":
		return s.handleSubscriptionActivated(ctx, msg.Payload)
	case "subscription.canceled":
		return s.handleSubscriptionCanceled(ctx, msg.Payload)
	case "subscription.past_due":
		return s.handleSubscriptionPastDue(ctx, msg.Payload)
	default:
		log.Printf("[%s] Unhandled subscription event type: %s", s.Name(), baseEvent.Type)
	}

	return nil
}

func (s *PaymentSubscriber) handlePaymentSucceeded(ctx context.Context, payload []byte) error {
	var event events.PaymentSucceeded
	if err := json.Unmarshal(payload, &event); err != nil {
		return err
	}

	// TODO: Implement business logic
	// - Update entitlements in SaaS
	// - Send receipt notification
	// - Update analytics

	log.Printf("[%s] Payment succeeded: %s, amount: %d %s",
		s.Name(), event.ExternalID, event.Amount, event.Currency)
	return nil
}

func (s *PaymentSubscriber) handlePaymentFailed(ctx context.Context, payload []byte) error {
	var event events.PaymentFailed
	if err := json.Unmarshal(payload, &event); err != nil {
		return err
	}

	// TODO: Implement business logic
	// - Notify customer
	// - Update billing status

	log.Printf("[%s] Payment failed: %s, code: %s",
		s.Name(), event.ExternalID, event.FailureCode)
	return nil
}

func (s *PaymentSubscriber) handlePaymentRefunded(ctx context.Context, payload []byte) error {
	var event events.PaymentRefunded
	if err := json.Unmarshal(payload, &event); err != nil {
		return err
	}

	// TODO: Implement business logic
	// - Revoke entitlements if full refund
	// - Send notification

	log.Printf("[%s] Payment refunded: %s, amount: %d",
		s.Name(), event.ExternalID, event.RefundedAmount)
	return nil
}

func (s *PaymentSubscriber) handleSubscriptionActivated(ctx context.Context, payload []byte) error {
	var event events.SubscriptionActivated
	if err := json.Unmarshal(payload, &event); err != nil {
		return err
	}

	// TODO: Implement business logic
	// - Grant entitlements
	// - Send welcome email

	log.Printf("[%s] Subscription activated: %s", s.Name(), event.ExternalID)
	return nil
}

func (s *PaymentSubscriber) handleSubscriptionCanceled(ctx context.Context, payload []byte) error {
	var event events.SubscriptionCanceled
	if err := json.Unmarshal(payload, &event); err != nil {
		return err
	}

	// TODO: Implement business logic
	// - Revoke entitlements (or schedule for period end)
	// - Send confirmation

	log.Printf("[%s] Subscription canceled: %s, reason: %s",
		s.Name(), event.ExternalID, event.Reason)
	return nil
}

func (s *PaymentSubscriber) handleSubscriptionPastDue(ctx context.Context, payload []byte) error {
	var event events.SubscriptionPastDue
	if err := json.Unmarshal(payload, &event); err != nil {
		return err
	}

	// TODO: Implement business logic
	// - Send dunning email
	// - Potentially restrict access

	log.Printf("[%s] Subscription past due: %s, failures: %d",
		s.Name(), event.ExternalID, event.FailureCount)
	return nil
}
