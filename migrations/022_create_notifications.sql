-- 022_create_notifications.sql
-- StockWise: In-app notifications with read/unread status
-- Notifications are delivered in real-time via WebSocket and stored for offline retrieval.

CREATE TABLE notifications (
    id              UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID          NOT NULL,

    -- Recipient
    user_id         UUID          NOT NULL,

    -- Notification content
    type            VARCHAR(100)  NOT NULL,  -- 'low_stock', 'po_received', 'transfer_completed', etc.
    title           VARCHAR(255)  NOT NULL,
    message         TEXT          NOT NULL,

    -- Source entity reference (for click-through navigation)
    entity_type     VARCHAR(100),
    entity_id       UUID,

    -- Severity / importance
    severity        alert_severity DEFAULT 'info'::alert_severity,

    -- Delivery status
    is_read         BOOLEAN       NOT NULL DEFAULT FALSE,
    read_at         TIMESTAMPTZ,

    -- Delivery metadata
    channels        notification_channel[] NOT NULL DEFAULT ARRAY['in_app'::notification_channel],
    delivery_status JSONB         DEFAULT '{}',  -- {email_sent_at, sms_sent_at, webhook_response}

    -- WebSocket delivery
    ws_delivered    BOOLEAN       NOT NULL DEFAULT FALSE,
    ws_delivered_at TIMESTAMPTZ,

    -- Payload / extras
    payload         JSONB         DEFAULT '{}',  -- Extra data for notification rendering

    -- Actor (who triggered this notification)
    actor_id        UUID,
    actor_name      VARCHAR(255),

    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for user notification listing (paginated)
CREATE INDEX idx_notifications_user_id
    ON notifications(user_id, created_at DESC);

-- Index for unread count (real-time badge)
CREATE INDEX idx_notifications_unread
    ON notifications(user_id, is_read, created_at DESC)
    WHERE is_read = FALSE;

-- Index for organization-scoped user notifications
CREATE INDEX idx_notifications_organization_id
    ON notifications(organization_id, created_at DESC);

-- Index for entity reference lookups (notification center links)
CREATE INDEX idx_notifications_entity
    ON notifications(entity_type, entity_id)
    WHERE entity_type IS NOT NULL AND entity_id IS NOT NULL;

-- Index for type filtering (notification preferences)
CREATE INDEX idx_notifications_type
    ON notifications(user_id, type, created_at DESC);

-- Index for undelivered WebSocket notifications (reconnection delivery)
CREATE INDEX idx_notifications_ws_pending
    ON notifications(user_id)
    WHERE ws_delivered = FALSE AND is_read = FALSE
    ORDER BY created_at DESC;

-- Index for soft-delete / archival (after 90 days)
CREATE INDEX idx_notifications_created_at
    ON notifications(created_at DESC);

COMMENT ON TABLE notifications IS 'In-app notifications with read/unread status and WebSocket delivery tracking.';
COMMENT ON COLUMN notifications.ws_delivered     IS 'TRUE = delivered via WebSocket; FALSE = re-deliver on reconnection (EC-2)';
COMMENT ON COLUMN notifications.ws_delivered_at  IS 'Timestamp of WebSocket delivery confirmation';
COMMENT ON COLUMN notifications.payload           IS 'Additional data for notification rendering: {product_name, warehouse, quantity, ...}';