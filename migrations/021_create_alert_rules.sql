-- 021_create_alert_rules.sql
-- StockWise: Configurable alert rules with condition types
-- Each rule triggers a notification when its condition is met.

CREATE TABLE alert_rules (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL,

    name              VARCHAR(255)  NOT NULL,
    description       TEXT,

    -- Rule status
    is_enabled        BOOLEAN       NOT NULL DEFAULT TRUE,

    -- Alert scope: NULL scope = all products/warehouses, specific IDs = filtered
    scope_type        VARCHAR(50),  -- 'product', 'category', 'warehouse', 'supplier', 'all'
    scope_ids         UUID[],       -- Array of specific entity IDs to monitor

    -- Condition
    condition_type    condition_type NOT NULL,

    -- Condition parameters (JSONB for flexibility)
    -- low_stock:          {threshold: 10, comparison: "less_than"}
    -- excess_stock:       {threshold: 1000, comparison: "greater_than"}
    -- reorder_point:      {product_id: uuid, warehouse_id: uuid}
    -- expiring_soon:      {days_until_expiry: 30}
    -- demand_forecast:    {demand_multiplier: 3.0}
    -- supplier_lead_time: {supplier_id: uuid, days: 14}
    -- usage_rate:         {avg_usage_days: 7, threshold: 1.5}
    conditions        JSONB         NOT NULL DEFAULT '{}',

    -- Alert severity
    severity          alert_severity NOT NULL DEFAULT 'warning'::alert_severity,

    -- Notification channels
    channels          notification_channel[] NOT NULL DEFAULT ARRAY['in_app'::notification_channel],
    notify_roles      user_role[],           -- Notify users with these roles (e.g., ['admin', 'staff'])
    notify_user_ids   UUID[],                -- Direct user notifications

    -- Escalation
    escalate_after_minutes  INT,
    escalation_channels     notification_channel[],

    -- Cooldown: suppress duplicate alerts within this window (in minutes)
    cooldown_minutes  INT           DEFAULT 0,

    -- Last triggered
    last_triggered_at TIMESTAMPTZ,
    trigger_count     INT           DEFAULT 0,

    deleted_at        TIMESTAMPTZ,

    created_by        UUID,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for enabled rules lookup (alert engine polling)
CREATE INDEX idx_alert_rules_enabled
    ON alert_rules(organization_id)
    WHERE is_enabled = TRUE AND deleted_at IS NULL;

-- Index for scope filtering
CREATE INDEX idx_alert_rules_scope
    ON alert_rules(organization_id, scope_type)
    WHERE is_enabled = TRUE;

-- Index for condition type filtering
CREATE INDEX idx_alert_rules_condition_type
    ON alert_rules(organization_id, condition_type, is_enabled)
    WHERE is_enabled = TRUE;

-- Index for soft-delete cleanup
CREATE INDEX idx_alert_rules_deleted_at
    ON alert_rules(deleted_at)
    WHERE deleted_at IS NOT NULL;

COMMENT ON TABLE alert_rules IS 'Configurable alert rules with flexible conditions and notification routing.';
COMMENT ON COLUMN alert_rules.conditions      IS 'JSONB condition parameters — structure varies by condition_type';
COMMENT ON COLUMN alert_rules.notify_roles    IS 'Notify all users in the org with these roles (owner always notified for critical)';
COMMENT ON COLUMN alert_rules.cooldown_minutes IS 'Prevent alert spam: suppress if same rule triggered within this window';