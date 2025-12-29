-- =============================================================================
-- Payment Methods Table
-- =============================================================================
-- Stores tokenized payment method references for customers.
-- =============================================================================

CREATE TABLE IF NOT EXISTS payment_methods (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(32) UNIQUE NOT NULL,
    customer_id UUID NOT NULL REFERENCES customers(id),
    
    -- Type and status
    type VARCHAR(30) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    
    -- Type-specific details
    card_details JSONB,
    pix_details JSONB,
    bank_slip_details JSONB,
    
    -- Provider reference
    provider_name VARCHAR(50),
    provider_payment_method_id VARCHAR(255),
    provider_metadata JSONB,
    
    -- Billing address
    billing_address JSONB,
    
    -- Flags
    is_default BOOLEAN NOT NULL DEFAULT false,
    
    -- Audit fields
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    version BIGINT NOT NULL DEFAULT 1
);

CREATE INDEX idx_payment_methods_customer ON payment_methods(customer_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_payment_methods_default ON payment_methods(customer_id, is_default) WHERE is_default = true AND deleted_at IS NULL;
CREATE INDEX idx_payment_methods_fingerprint ON payment_methods(customer_id, (card_details->>'fingerprint')) WHERE card_details IS NOT NULL;

-- =============================================================================
-- Payments Table
-- =============================================================================
-- Records all payment transactions.
-- =============================================================================

CREATE TABLE IF NOT EXISTS payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(32) UNIQUE NOT NULL,
    idempotency_key VARCHAR(255) UNIQUE NOT NULL,
    
    -- Relationships
    customer_id UUID NOT NULL REFERENCES customers(id),
    subscription_id UUID,  -- FK added after subscriptions table
    payment_method_id UUID REFERENCES payment_methods(id),
    
    -- Payment details
    type VARCHAR(30) NOT NULL,
    amount BIGINT NOT NULL,
    currency VARCHAR(3) NOT NULL,
    description TEXT,
    
    -- State machine
    status VARCHAR(20) NOT NULL DEFAULT 'created',
    failure_code VARCHAR(100),
    failure_message TEXT,
    
    -- Provider reference
    provider_name VARCHAR(50),
    provider_payment_id VARCHAR(255),
    provider_metadata JSONB,
    
    -- Refund tracking
    refunded_amount BIGINT NOT NULL DEFAULT 0,
    refunded_at TIMESTAMPTZ,
    
    -- Expiration
    expires_at TIMESTAMPTZ,
    
    -- Audit fields
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    version BIGINT NOT NULL DEFAULT 1
);

CREATE INDEX idx_payments_customer ON payments(customer_id);
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_payments_created ON payments(created_at DESC);
CREATE INDEX idx_payments_idempotency ON payments(idempotency_key);
CREATE INDEX idx_payments_provider ON payments(provider_name, provider_payment_id);
CREATE INDEX idx_payments_pending_expired ON payments(expires_at) WHERE status = 'pending' AND expires_at IS NOT NULL;

-- =============================================================================
-- Refunds Table
-- =============================================================================
-- Records refund transactions against payments.
-- =============================================================================

CREATE TABLE IF NOT EXISTS refunds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(32) UNIQUE NOT NULL,
    idempotency_key VARCHAR(255) UNIQUE NOT NULL,
    
    -- Relationships
    payment_id UUID NOT NULL REFERENCES payments(id),
    customer_id UUID NOT NULL REFERENCES customers(id),
    
    -- Refund details
    amount BIGINT NOT NULL,
    currency VARCHAR(3) NOT NULL,
    reason VARCHAR(50) NOT NULL,
    notes TEXT,
    
    -- State
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    failure_code VARCHAR(100),
    failure_message TEXT,
    
    -- Provider reference
    provider_name VARCHAR(50),
    provider_refund_id VARCHAR(255),
    provider_metadata JSONB,
    
    -- Audit fields
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    version BIGINT NOT NULL DEFAULT 1
);

CREATE INDEX idx_refunds_payment ON refunds(payment_id);
CREATE INDEX idx_refunds_customer ON refunds(customer_id);
CREATE INDEX idx_refunds_status ON refunds(status);
CREATE INDEX idx_refunds_idempotency ON refunds(idempotency_key);
