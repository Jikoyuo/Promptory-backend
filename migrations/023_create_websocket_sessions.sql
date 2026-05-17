-- 023_create_websocket_sessions.sql
-- StockWise: WebSocket connection tracking for real-time alert delivery
-- Supports NFR-3: 100+ concurrent WebSocket connections per org.

CREATE TABLE websocket_sessions (
    id              UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID          NOT NULL,

    -- User context
    user_id         UUID          NOT NULL,

    -- Connection metadata
    session_id      VARCHAR(255)  NOT NULL UNIQUE,  -- Client-provided session token

    -- Transport
    transport       VARCHAR(20)   NOT NULL DEFAULT 'websocket',  -- 'websocket', 'sse'
    user_agent      VARCHAR(500),

    -- Connection endpoint
    remote_ip       INET,

    -- Heartbeat / status
    is_active       BOOLEAN       NOT NULL DEFAULT TRUE,
    last_ping_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    -- Subscription filters (which events this session receives)
    subscribed_warehouses UUID[],  -- Filter: only warehouse events
    subscribed_products   UUID[],  -- Filter: only product events
    subscribed_alerts     alert_severity[],  -- Filter: severity level

    -- Alerts (NFR-3): concurrent connection count per org tracked here
    connection_count INT           DEFAULT 1,

    -- Connection lifecycle
    connected_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    disconnected_at TIMESTAMPTZ
);

-- Index for user session lookups
CREATE INDEX idx_websocket_sessions_user_id
    ON websocket_sessions(user_id, is_active)
    WHERE is_active = TRUE;

-- Index for org concurrent connection count (NFR-3 monitoring)
CREATE INDEX idx_websocket_sessions_org_active
    ON websocket_sessions(organization_id, is_active)
    WHERE is_active = TRUE;

-- Index for session ping (stale connection cleanup)
CREATE INDEX idx_websocket_sessions_last_ping
    ON websocket_sessions(last_ping_at)
    WHERE is_active = TRUE;

-- Index for org active session count aggregation
CREATE INDEX idx_websocket_sessions_org_count
    ON websocket_sessions(organization_id)
    WHERE is_active = TRUE;

COMMENT ON TABLE websocket_sessions IS 'WebSocket connection tracking for real-time alert delivery (NFR-3: 100+ connections per org).';
COMMENT ON COLUMN websocket_sessions.session_id     IS 'Client-generated session token passed on WS handshake';
COMMENT ON COLUMN websocket_sessions.last_ping_at   IS 'Heartbeat timestamp; sessions with last_ping > 30s ago are stale';
COMMENT ON COLUMN websocket_sessions.subscribed_warehouses IS 'Per-session event filtering: only deliver alerts for these warehouses';