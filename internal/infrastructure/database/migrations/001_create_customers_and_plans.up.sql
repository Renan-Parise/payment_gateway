-- =============================================================================
-- Customers Table
-- =============================================================================
-- Represents billable entities synced from the SaaS platform.
-- =============================================================================

CREATE TABLE IF NOT EXISTS customers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(32) UNIQUE NOT NULL,
    
    -- Source system reference
    source_type VARCHAR(50) NOT NULL,
    source_id VARCHAR(255) NOT NULL,
    
    -- Customer details
    type VARCHAR(20) NOT NULL DEFAULT 'individual',
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    
    -- Billing details (JSONB for flexibility)
    billing_details JSONB NOT NULL DEFAULT '{}',
    tax_info JSONB,
    
    -- Default currency
    default_currency VARCHAR(3) NOT NULL DEFAULT 'BRL',
    
    -- Provider references (one per provider)
    provider_refs JSONB NOT NULL DEFAULT '{}',
    
    -- Custom metadata
    metadata JSONB NOT NULL DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Optimistic locking
    version BIGINT NOT NULL DEFAULT 1,
    
    -- Ensure unique source reference
    CONSTRAINT unique_source_ref UNIQUE (source_type, source_id)
);

-- Indexes for common queries
CREATE INDEX idx_customers_external_id ON customers(external_id);
CREATE INDEX idx_customers_source ON customers(source_type, source_id);
CREATE INDEX idx_customers_status ON customers(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_customers_email ON customers((billing_details->>'email')) WHERE deleted_at IS NULL;

-- =============================================================================
-- Plans Table
-- =============================================================================
-- Represents subscription plans in the product catalog.
-- =============================================================================

CREATE TABLE IF NOT EXISTS plans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(32) UNIQUE NOT NULL,
    
    -- Product reference (from SaaS)
    product_id VARCHAR(255) NOT NULL,
    product_name VARCHAR(255) NOT NULL,
    
    -- Plan details
    name VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    
    -- Features/entitlements
    features JSONB NOT NULL DEFAULT '[]',
    
    -- Metadata
    metadata JSONB NOT NULL DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    version BIGINT NOT NULL DEFAULT 1
);

CREATE INDEX idx_plans_external_id ON plans(external_id);
CREATE INDEX idx_plans_product_id ON plans(product_id);
CREATE INDEX idx_plans_status ON plans(status) WHERE deleted_at IS NULL;

-- =============================================================================
-- Prices Table
-- =============================================================================
-- Represents pricing configurations for plans.
-- =============================================================================

CREATE TABLE IF NOT EXISTS prices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(32) UNIQUE NOT NULL,
    plan_id UUID NOT NULL REFERENCES plans(id),
    
    -- Price details
    currency VARCHAR(3) NOT NULL,
    unit_amount BIGINT NOT NULL,
    
    -- Billing configuration
    billing_interval VARCHAR(20) NOT NULL,
    billing_interval_count INT NOT NULL DEFAULT 1,
    
    -- Pricing model
    pricing_model VARCHAR(20) NOT NULL DEFAULT 'flat',
    billing_scheme VARCHAR(20) NOT NULL DEFAULT 'per_unit',
    
    -- Tiered pricing
    tier_mode VARCHAR(20),
    tiers JSONB,
    
    -- Metered billing
    usage_aggregation VARCHAR(20),
    
    -- Trial
    trial_period_days INT NOT NULL DEFAULT 0,
    
    -- Status
    active BOOLEAN NOT NULL DEFAULT true,
    
    -- Metadata
    metadata JSONB NOT NULL DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    version BIGINT NOT NULL DEFAULT 1
);

CREATE INDEX idx_prices_external_id ON prices(external_id);
CREATE INDEX idx_prices_plan_id ON prices(plan_id);
CREATE INDEX idx_prices_active ON prices(plan_id, active) WHERE active = true;
