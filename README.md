# Payment Gateway Service

A provider-agnostic payment orchestration layer for SaaS platforms. This service acts as the central payment gateway between internal SaaS services and external payment providers.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           SaaS Platform Services                            │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │    Users    │  │   Billing   │  │ Entitlements│  │ Notifications│       │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘        │
└─────────┼────────────────┼────────────────┼────────────────┼────────────────┘
          │                │                │                │
          └────────────────┴────────────────┴────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                        PAYMENT GATEWAY SERVICE                              │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                      Public API Layer (Transport)                    │   │
│  │   • HTTP REST Endpoints                                              │   │
│  │   • Webhook Ingestion Endpoints                                      │   │
│  │   • Request/Response DTOs                                            │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    │                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Application Layer (Use Cases)                    │   │
│  │   • PaymentService      • CustomerService                            │   │
│  │   • SubscriptionService • PlanService                                │   │
│  │   • Orchestration, Validation, Business Rules                        │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    │                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                        Domain Layer (Core)                           │   │
│  │   ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌───────────┐  │   │
│  │   │  Payments   │  │  Customers  │  │Subscriptions│  │   Plans   │  │   │
│  │   │  - Entity   │  │  - Entity   │  │  - Entity   │  │ - Entity  │  │   │
│  │   │  - States   │  │  - States   │  │  - States   │  │ - Pricing │  │   │
│  │   │  - Rules    │  │  - Rules    │  │  - Rules    │  │ - Tiers   │  │   │
│  │   └─────────────┘  └─────────────┘  └─────────────┘  └───────────┘  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    │                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Provider Abstraction Layer                       │   │
│  │   ┌─────────────────────────────────────────────────────────────┐   │   │
│  │   │           PaymentProvider Interface (Contract)               │   │   │
│  │   │  • CreatePayment    • CreateRefund    • CreateSubscription   │   │   │
│  │   │  • CreateCustomer   • AttachPaymentMethod                    │   │   │
│  │   │  • VerifyWebhook    • NormalizeWebhook                       │   │   │
│  │   └─────────────────────────────────────────────────────────────┘   │   │
│  │              │                │                │                     │   │
│  │   ┌──────────▼───┐  ┌─────────▼───┐  ┌────────▼────┐               │   │
│  │   │ AbacatePay   │  │  Stripe     │  │   PagBank   │  (Future)     │   │
│  │   │  Adapter     │  │  Adapter    │  │   Adapter   │               │   │
│  │   └──────────────┘  └─────────────┘  └─────────────┘               │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    │                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Infrastructure Layer                             │   │
│  │   • PostgreSQL (Repository Implementations)                          │   │
│  │   • Redis (Cache, PubSub, Idempotency)                              │   │
│  │   • Event Publisher (Outbox Pattern)                                 │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                        External Payment Providers                           │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │ Abacate Pay │  │   Stripe    │  │   PagBank   │  │    Others   │        │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘        │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Core Domains

### 1. Payments Domain
Handles all payment transactions including one-time and recurring payments.

**Payment State Machine:**
```
                    ┌──────────────┐
                    │   CREATED    │
                    └──────┬───────┘
                           │
                           ▼
                    ┌──────────────┐
           ┌────────│   PENDING    │────────┐
           │        └──────┬───────┘        │
           │               │                │
           ▼               ▼                ▼
    ┌──────────────┐ ┌──────────────┐ ┌──────────────┐
    │   CANCELED   │ │  SUCCEEDED   │ │    FAILED    │
    └──────────────┘ └──────┬───────┘ └──────────────┘
                           │
                           ▼
                    ┌──────────────┐
                    │   REFUNDED   │
                    └──────────────┘
```

### 2. Customers Domain
Manages billable entities synced from the SaaS platform.

### 3. Subscriptions Domain
Handles recurring billing with full lifecycle management.

**Subscription State Machine:**
```
                         ┌──────────────┐
                         │   CREATED    │
                         └──────┬───────┘
                                │
                                ▼
                         ┌──────────────┐
              ┌──────────│   ACTIVE     │──────────┐
              │          └──────┬───────┘          │
              │                 │                  │
              ▼                 ▼                  ▼
       ┌──────────────┐  ┌──────────────┐  ┌──────────────┐
       │   PAUSED     │  │  PAST_DUE    │  │  CANCELED    │
       └──────┬───────┘  └──────┬───────┘  └──────────────┘
              │                 │
              │                 ▼
              │          ┌──────────────┐
              └──────────│   EXPIRED    │
                         └──────────────┘
```

### 4. Plans & Pricing Domain
Manages the product catalog with flexible pricing models.

## Directory Structure

```
internal/
├── domain/                      # Core business logic
│   ├── payments/
│   │   ├── entity/              # Payment, PaymentMethod, Refund entities
│   │   ├── repository/          # Repository interfaces
│   │   └── service/             # PaymentService interface & DTOs
│   ├── customers/
│   │   ├── entity/              # Customer entity
│   │   ├── repository/          # Repository interface
│   │   └── service/             # CustomerService interface & DTOs
│   ├── subscriptions/
│   │   ├── entity/              # Subscription entity with state machine
│   │   ├── repository/          # Repository interface
│   │   └── service/             # SubscriptionService interface & DTOs
│   └── plans/
│       ├── entity/              # Plan, Price entities with tiers
│       ├── repository/          # Repository interfaces
│       └── service/             # PlanService interface & DTOs
│
├── providers/                   # Provider abstraction layer
│   ├── contract.go              # PaymentProvider interface
│   ├── factory.go               # Provider factory & selector
│   └── abacatepay/
│       └── adapter.go           # Abacate Pay adapter (placeholder)
│
├── events/                      # Domain events
│   ├── domain_events.go         # Event definitions
│   └── publisher.go             # EventPublisher interface
│
├── webhooks/                    # Webhook handling
│   └── handler.go               # Webhook processing abstractions
│
├── idempotency/                 # Idempotency handling
│   └── idempotency.go           # IdempotencyStore, IdempotencyHandler
│
├── metrics/                     # Observability
│   └── metrics.go               # MetricsRecorder, PaymentMetrics, etc.
│
├── resilience/                  # Fault tolerance
│   └── resilience.go            # Retry, CircuitBreaker, RateLimiter
│
├── infrastructure/              # External dependencies
│   ├── database/
│   │   ├── postgres.go
│   │   └── migrations/          # SQL migrations
│   └── cache/
│       └── redis.go
│
├── container/                   # Dependency injection
│   └── container.go
│
└── services/                    # Background services
    ├── cronjob/
    ├── pubsub/
    └── subscribers/
```

## Design Principles

### 1. Provider Agnosticism
- Provider terminology **never** leaks into public APIs
- All provider-specific logic is encapsulated in adapters
- Adding new providers requires no changes to public contracts

### 2. Idempotency
- All write operations accept an `idempotency_key`
- Duplicate requests return the same result without side effects
- Webhook processing tracks processed event IDs

### 3. Event-Driven Architecture
- Domain events are the source of truth for state changes
- Events are published via outbox pattern for reliability
- Downstream services subscribe to canonical events

### 4. Eventual Consistency
- Async workflows are first-class citizens
- State machines handle all valid transitions
- Retry policies are configurable per operation

### 5. Resilience Patterns
- **Retry** - Exponential backoff with jitter for transient failures
- **Circuit Breaker** - Prevent cascading failures to unhealthy providers
- **Rate Limiting** - Respect provider API limits
- **Bulkhead** - Isolate provider calls to prevent resource exhaustion

### 6. Observability
- Metrics for payments, subscriptions, providers, and webhooks
- Standard tags for filtering and aggregation
- Histogram buckets for latency and amount distributions

## Key Interfaces

### PaymentProvider (Provider Contract)
```go
type PaymentProvider interface {
    Name() string
    Capabilities() ProviderCapabilities
    
    // Customer Operations
    CreateCustomer(ctx, req) (*CustomerResult, error)
    
    // Payment Operations
    CreatePayment(ctx, req) (*PaymentResult, error)
    CancelPayment(ctx, providerPaymentID, idempotencyKey) error
    
    // Refund Operations
    CreateRefund(ctx, req) (*RefundResult, error)
    
    // Subscription Operations
    CreateSubscription(ctx, req) (*SubscriptionResult, error)
    
    // Webhook Operations
    VerifyWebhook(ctx, payload, signature, timestamp) error
    NormalizeWebhook(ctx, payload) (*NormalizedWebhookEvent, error)
}
```

### PaymentService (Application Layer)
```go
type PaymentService interface {
    CreatePayment(ctx, req) (*PaymentResult, error)
    GetPayment(ctx, externalID) (*Payment, error)
    CancelPayment(ctx, externalID, idempotencyKey) (*PaymentResult, error)
    CreateRefund(ctx, req) (*RefundResult, error)
    ListPaymentsByCustomer(ctx, customerID, opts) (*PaymentListResult, error)
}
```

## Ownership Boundaries

| Domain | Owned By Gateway | Synced From SaaS |
|--------|-----------------|------------------|
| Payments | ✅ Full ownership | - |
| Refunds | ✅ Full ownership | - |
| Subscriptions | ✅ Full ownership | - |
| Plans/Pricing | ✅ Full ownership | Product catalog |
| Customers | ⚡ Billing data | User profiles |
| Entitlements | ❌ Emits events | Managed by SaaS |
| Notifications | ❌ Emits events | Managed by SaaS |

## Event Types

### Payment Events
- `payment.created` - Payment initiated
- `payment.succeeded` - Payment completed
- `payment.failed` - Payment failed
- `payment.refunded` - Payment refunded

### Subscription Events
- `subscription.created` - Subscription created
- `subscription.activated` - Subscription active
- `subscription.past_due` - Payment failed
- `subscription.canceled` - Subscription ended
- `subscription.renewed` - New billing cycle

### Customer Events
- `customer.created` - Customer registered
- `customer.suspended` - Billing issues
- `customer.reactivated` - Restored

## Getting Started

### Prerequisites
- Go 1.21+
- PostgreSQL 14+
- Redis 7+
- Docker & Docker Compose

### Running Locally
```bash
# Start dependencies
docker-compose up -d

# Run migrations
go run cmd/migrate/main.go up

# Start the server
go run cmd/api/main.go
```

## Adding a New Provider

1. Create a new package under `internal/providers/{provider_name}/`
2. Implement the `PaymentProvider` interface
3. Register the provider in the factory during initialization
4. Map provider-specific webhooks to canonical events

```go
// Example: Adding a new provider
type MyNewProvider struct {
    // config, http client, etc.
}

func (p *MyNewProvider) Name() string {
    return "mynewprovider"
}

func (p *MyNewProvider) Capabilities() providers.ProviderCapabilities {
    return providers.ProviderCapabilities{
        SupportsCards: true,
        SupportsPix: true,
        // ...
    }
}

// Implement all PaymentProvider methods...
```