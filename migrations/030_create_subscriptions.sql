-- 030_create_subscriptions.sql
-- StockWise: Stripe subscription tracking for organization billing
-- Mirrors Stripe subscription data locally for offline billing queries and webhook resilience.

CREATE TABLE subscriptions (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL REFERENCES organizations(id),

    -- Stripe references
    stripe_customer_id   VARCHAR(255) NOT NULL,
    stripe_subscription_id VARCHAR(255) NOT NULL UNIQUE,
    stripe_price_id     VARCHAR(255),

    -- Subscription details
    plan              plan_type     NOT NULL,
    status            subscription_status NOT NULL DEFAULT 'active'::subscription_status,

    -- Billing cycle
    billing_cycle     VARCHAR(20)   DEFAULT 'monthly'::VARCHAR,  -- 'monthly', 'annual'
    current_period_start TIMESTAMPTZ,
    current_period_end   TIMESTAMPTZ,
    trial_end         TIMESTAMPTZ,

    -- Financials
    amount_cents      BIGINT        DEFAULT 0,
    currency          VARCHAR(3)   DEFAULT 'USD',

    -- Payment
    default_payment_method_id VARCHAR(255),

    -- Cancellation
    cancel_at_period_end BOOLEAN    DEFAULT FALSE,
    cancelled_at        TIMESTAMPTZ,
    cancellation_reason TEXT,

    -- Webhook tracking
    stripe_event_id   VARCHAR(255),  -- Last processed Stripe event ID (idempotency)
    last_webhook_at   TIMESTAMPTZ,

    -- Metadata
    metadata          JSONB         DEFAULT '{}',

    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for org subscription lookup
CREATE INDEX idx_subscriptions_organization_id
    ON subscriptions(organization_id);

-- Index for Stripe customer lookups (webhook routing)
CREATE INDEX idx_subscriptions_stripe_customer
    ON subscriptions(stripe_customer_id);

-- Index for Stripe subscription lookups (webhook routing)
CREATE INDEX idx_subscriptions_stripe_id
    ON subscriptions(stripe_subscription_id);

-- Index for status filtering
CREATE INDEX idx_subscriptions_status
    ON subscriptions(status)
    WHERE status != 'cancelled'::subscription_status;

-- Index for expiring trial subscriptions (conversion email job)
CREATE INDEX idx_subscriptions_trial_end
    ON subscriptions(trial_end)
    WHERE status = 'trialing'::subscription_status AND trial_end IS NOT NULL;

-- Index for period-end notifications
CREATE INDEX idx_subscriptions_period_end
    ON subscriptions(current_period_end)
    WHERE status = 'active'::subscription_status;

-- Index for webhook idempotency
CREATE INDEX idx_subscriptions_stripe_event
    ON subscriptions(stripe_event_id)
    WHERE stripe_event_id IS NOT NULL;

COMMENT ON TABLE subscriptions IS 'Stripe subscription tracking: mirrors Stripe data locally for billing queries and webhook resilience.';
COMMENT ON COLUMN subscriptions.stripe_event_id    IS 'Last processed Stripe event ID; used for webhook idempotency checks';
COMMENT ON COLUMN subscriptions.cancel_at_period_end IS 'TRUE = subscription cancels at end of current period (already in grace period)';
COMMENT ON COLUMN subscriptions.metadata           IS 'Stripe metadata: {salesforce_lead_id, onboarding_channel, ...}';