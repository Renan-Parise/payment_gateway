-- =============================================================================
-- Subscriptions Table
-- =============================================================================
-- Records recurring billing subscriptions.
-- =============================================================================

CREATE TABLE IF NOT EXISTS subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(32) UNIQUE NOT NULL,
    
    -- Relationships
    customer_id UUID NOT NULL REFERENCES customers(id),
    payment_method_id UUID REFERENCES payment_methods(id),
    
    -- Subscription items (JSONB array of items with plan/price references)
    items JSONB NOT NULL DEFAULT '[]',
    
    -- Billing configuration
    billing_interval VARCHAR(20) NOT NULL,
    billing_interval_count INT NOT NULL DEFAULT 1,
    billing_anchor INT,
    
    -- Current billing cycle
    current_period_start TIMESTAMPTZ,
    current_period_end TIMESTAMPTZ,
    current_cycle_number INT NOT NULL DEFAULT 0,
    
    -- State machine
    status VARCHAR(20) NOT NULL DEFAULT 'created',
    
    -- Trial period
    trial_start TIMESTAMPTZ,
    trial_end TIMESTAMPTZ,
    
    -- Cancellation
    cancel_at TIMESTAMPTZ,
    canceled_at TIMESTAMPTZ,
    cancellation_reason VARCHAR(50),
    
    -- Pause
    pause_start TIMESTAMPTZ,
    pause_end TIMESTAMPTZ,
    pause_resume_at TIMESTAMPTZ,
    
    -- Payment retry state
    failed_payment_count INT NOT NULL DEFAULT 0,
    last_payment_error TEXT,
    next_retry_at TIMESTAMPTZ,
    
    -- Provider reference
    provider_name VARCHAR(50),
    provider_subscription_id VARCHAR(255),
    provider_metadata JSONB,
    
    -- Metadata
    metadata JSONB NOT NULL DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    version BIGINT NOT NULL DEFAULT 1
);

CREATE INDEX idx_subscriptions_customer ON subscriptions(customer_id);
CREATE INDEX idx_subscriptions_status ON subscriptions(status);
CREATE INDEX idx_subscriptions_renewal ON subscriptions(current_period_end) WHERE status IN ('active', 'past_due');
CREATE INDEX idx_subscriptions_retry ON subscriptions(next_retry_at) WHERE status = 'past_due' AND next_retry_at IS NOT NULL;
CREATE INDEX idx_subscriptions_cancel ON subscriptions(cancel_at) WHERE cancel_at IS NOT NULL AND canceled_at IS NULL;
CREATE INDEX idx_subscriptions_provider ON subscriptions(provider_name, provider_subscription_id);

-- Add foreign key from payments to subscriptions
ALTER TABLE payments ADD CONSTRAINT fk_payments_subscription 
    FOREIGN KEY (subscription_id) REFERENCES subscriptions(id);

CREATE INDEX idx_payments_subscription ON payments(subscription_id) WHERE subscription_id IS NOT NULL;

-- =============================================================================
-- Webhook Events Table
-- =============================================================================
-- Stores processed webhook events for idempotency and audit.
-- =============================================================================

CREATE TABLE IF NOT EXISTS webhook_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Event identification
    event_id VARCHAR(255) UNIQUE NOT NULL,  -- Provider's event ID
    provider_name VARCHAR(50) NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    
    -- Processing status
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    success BOOLEAN NOT NULL,
    error_message TEXT,
    
    -- Raw payload (for debugging)
    raw_payload JSONB,
    
    -- Audit
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_webhook_events_id ON webhook_events(event_id);
CREATE INDEX idx_webhook_events_provider ON webhook_events(provider_name, event_type);
CREATE INDEX idx_webhook_events_created ON webhook_events(created_at);

-- =============================================================================
-- Outbox Table (for reliable event publishing)
-- =============================================================================

CREATE TABLE IF NOT EXISTS outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Event details
    event_id VARCHAR(255) NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    topic VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,
    
    -- Processing state
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ,
    retry_count INT NOT NULL DEFAULT 0,
    last_error TEXT,
    
    -- Index for polling unprocessed events
    CONSTRAINT outbox_unprocessed_idx CHECK (processed_at IS NULL OR processed_at IS NOT NULL)
);

CREATE INDEX idx_outbox_pending ON outbox(created_at) WHERE processed_at IS NULL;
CREATE INDEX idx_outbox_processed ON outbox(processed_at) WHERE processed_at IS NOT NULL;

-- =============================================================================
-- Outbound Webhooks Table
-- =============================================================================
-- Stores webhooks to be sent to external SaaS systems.
-- =============================================================================

CREATE TABLE IF NOT EXISTS outbound_webhooks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Destination
    endpoint_id VARCHAR(255) NOT NULL,
    endpoint_url TEXT NOT NULL,
    
    -- Event details
    event_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,
    signature VARCHAR(255),
    
    -- Delivery status
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    sent_at TIMESTAMPTZ,
    status_code INT,
    response_body TEXT,
    
    -- Retry handling
    retry_count INT NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMPTZ,
    last_error TEXT,
    
    -- Audit
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_outbound_webhooks_pending ON outbound_webhooks(next_retry_at) WHERE status = 'pending';
CREATE INDEX idx_outbound_webhooks_endpoint ON outbound_webhooks(endpoint_id);

-- =============================================================================
-- Webhook Endpoints Table
-- =============================================================================
-- Stores webhook endpoint configurations.
-- =============================================================================

CREATE TABLE IF NOT EXISTS webhook_endpoints (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Endpoint configuration
    url TEXT NOT NULL,
    secret VARCHAR(255) NOT NULL,  -- For signing webhooks
    description TEXT,
    
    -- Event filtering
    event_types JSONB NOT NULL DEFAULT '[]',  -- Empty = all events
    
    -- Status
    active BOOLEAN NOT NULL DEFAULT true,
    
    -- Audit
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_webhook_endpoints_active ON webhook_endpoints(active) WHERE active = true;
