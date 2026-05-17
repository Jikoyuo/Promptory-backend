-- 001_create_organizations.sql
-- StockWise: Organization / tenant management table
-- Each organization is a separate tenant with its own plan, settings, and data isolation.

CREATE TABLE organizations (
    id            UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    name          CITEXT      NOT NULL,
    slug          CITEXT      NOT NULL UNIQUE,
    plan          plan_type   NOT NULL DEFAULT 'free'::plan_type,
    timezone      VARCHAR(50) NOT NULL DEFAULT 'UTC',
    currency      VARCHAR(3)  NOT NULL DEFAULT 'USD',
    logo_url      VARCHAR(500),
    contact_email VARCHAR(255) NOT NULL,
    billing_email VARCHAR(255) NOT NULL DEFAULT contact_email,

    -- Stripe subscription tracking
    stripe_customer_id   VARCHAR(255),
    stripe_subscription_id VARCHAR(255),
    stripe_price_id      VARCHAR(255),

    -- Plan limits (cached here to avoid repeated Stripe calls)
    max_users        INT NOT NULL DEFAULT 1,
    max_warehouses   INT NOT NULL DEFAULT 1,
    max_products     INT NOT NULL DEFAULT 50,

    -- Feature flags (JSONB for flexibility)
    features        JSONB NOT NULL DEFAULT '{}',
    settings        JSONB NOT NULL DEFAULT '{}',

    -- Subscription status
    subscription_status subscription_status NOT NULL DEFAULT 'active'::subscription_status,
    trial_ends_at       TIMESTAMPTZ,

    -- Soft delete support
    deleted_at      TIMESTAMPTZ,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for slug lookups (authentication, onboarding)
CREATE INDEX idx_organizations_slug ON organizations(slug);

-- Index for subscription status queries (billing cleanup jobs)
CREATE INDEX idx_organizations_subscription_status ON organizations(subscription_status);

-- Index for deleted org cleanup
CREATE INDEX idx_organizations_deleted_at ON organizations(deleted_at) WHERE deleted_at IS NOT NULL;

COMMENT ON TABLE organizations IS 'Multi-tenant organization / account table. Each org maps to one Stripe customer.';
COMMENT ON COLUMN organizations.plan            IS 'Subscription plan: free, starter, pro, enterprise';
COMMENT ON COLUMN organizations.features        IS 'Feature flags per plan (e.g., {serial_tracking: true, multi_warehouse: false})';
COMMENT ON COLUMN organizations.subscription_status IS 'Active, trialing, past_due, cancelled, unpaid';