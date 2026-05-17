-- 028_create_integrations.sql
-- StockWise: E-commerce platform connections (Shopify, Tokopedia, Lazada, WooCommerce)
-- Each integration has its own API credentials, sync configuration, and connection status.

CREATE TABLE integrations (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL REFERENCES organizations(id),

    name              VARCHAR(255)  NOT NULL,
    platform          integration_type NOT NULL,

    -- Connection status
    status            VARCHAR(30)  NOT NULL DEFAULT 'disconnected'::VARCHAR,  -- 'connected', 'disconnected', 'error', 'syncing'

    -- Platform-specific connection details
    -- Shopify: {shop_domain, access_token, api_version}
    -- Tokopedia: {shop_id, access_token, auth_code}
    -- Lazada: {seller_id, access_token, app_key, app_secret}
    -- WooCommerce: {site_url, consumer_key, consumer_secret}
    -- Custom: {webhook_url, api_key, secret_key}
    connection_config JSONB         NOT NULL DEFAULT '{}',

    -- API credentials stored encrypted (pgcrypto)
    -- access_token, api_key, app_secret all encrypted at rest
    encrypted_credentials TEXT,

    -- Sync configuration
    sync_config        JSONB         DEFAULT '{}',
    -- {inventory_sync: true, order_sync: true, product_sync: true, bidirectional: true, auto_sync_interval_minutes: 15}

    -- Sync behavior
    bidirectional_sync BOOLEAN       NOT NULL DEFAULT TRUE,
    conflict_resolution VARCHAR(20)  DEFAULT 'local_wins'::VARCHAR,  -- 'local_wins', 'remote_wins', 'latest_wins'

    -- Last sync result
    last_sync_at       TIMESTAMPTZ,
    last_sync_status   sync_status,
    last_sync_error    TEXT,

    -- Webhook registration
    webhook_id         VARCHAR(255),
    webhook_secret     VARCHAR(255),

    -- Feature flags per integration
    features           JSONB         DEFAULT '{}',

    is_active          BOOLEAN       NOT NULL DEFAULT TRUE,

    created_by         UUID,
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for org integration listing
CREATE INDEX idx_integrations_organization_id
    ON integrations(organization_id);

-- Index for platform filtering
CREATE INDEX idx_integrations_platform
    ON integrations(organization_id, platform, is_active)
    WHERE is_active = TRUE;

-- Index for status monitoring
CREATE INDEX idx_integrations_status
    ON integrations(organization_id, status)
    WHERE status != 'connected'::VARCHAR;

-- Index for active integrations
CREATE INDEX idx_integrations_active
    ON integrations(organization_id)
    WHERE is_active = TRUE;

-- Index for webhook lookups (incoming webhook handler)
CREATE INDEX idx_integrations_webhook_id
    ON integrations(webhook_id)
    WHERE webhook_id IS NOT NULL;

COMMENT ON TABLE integrations IS 'E-commerce platform connections: Shopify, Tokopedia, Lazada, WooCommerce, custom webhook.';
COMMENT ON COLUMN integrations.encrypted_credentials IS 'AES-256 encrypted API tokens via pgcrypto extension; never logged in plaintext';
COMMENT ON COLUMN integrations.sync_config          IS 'Per-integration sync preferences and interval configuration';
COMMENT ON COLUMN integrations.conflict_resolution   IS 'On bidirectional sync conflict: local, remote, or latest timestamp wins';