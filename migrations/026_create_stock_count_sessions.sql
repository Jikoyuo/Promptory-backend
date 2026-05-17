-- 026_create_stock_count_sessions.sql
-- StockWise: Cycle count / stock count session workflow
-- A count session covers a specific warehouse (optionally a zone subset) for a time period.

CREATE TABLE stock_count_sessions (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL,

    -- Session reference
    session_number    VARCHAR(50)   NOT NULL,

    -- Scope
    warehouse_id      UUID          NOT NULL,
    zone_ids          UUID[],       -- Specific zones to count (NULL = all zones)

    -- Session type
    count_type        VARCHAR(30)   NOT NULL DEFAULT 'cycle_count'::VARCHAR,  -- 'cycle_count', 'full_audit', 'spot_check'

    -- Status
    status            VARCHAR(20)   NOT NULL DEFAULT 'in_progress'::VARCHAR,  -- 'in_progress', 'submitted', 'approved', 'completed', 'cancelled'

    -- Time window
    scheduled_date    DATE,
    started_at        TIMESTAMPTZ,
    completed_at      TIMESTAMPTZ,

    -- Counted vs expected summary
    total_lines       INT           DEFAULT 0,
    lines_counted     INT           DEFAULT 0,
    discrepancies     INT           DEFAULT 0,  -- Lines with qty mismatch
    total_system_qty  NUMERIC(12,3) DEFAULT 0,
    total_counted_qty  NUMERIC(12,3) DEFAULT 0,

    -- Approval workflow
    counted_by        UUID,
    submitted_by      UUID,
    submitted_at      TIMESTAMPTZ,
    approved_by       UUID,
    approved_at       TIMESTAMPTZ,

    -- Variance threshold: auto-flag if variance exceeds this %
    variance_threshold_pct NUMERIC(5,2) DEFAULT 5.00,  -- 5% default

    -- Notes
    notes             TEXT,
    discrepancy_notes TEXT,

    created_by        UUID,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for org session listing
CREATE INDEX idx_stock_count_sessions_org
    ON stock_count_sessions(organization_id, created_at DESC);

-- Index for warehouse sessions
CREATE INDEX idx_stock_count_sessions_warehouse
    ON stock_count_sessions(warehouse_id, status);

-- Index for status filtering
CREATE INDEX idx_stock_count_sessions_status
    ON stock_count_sessions(organization_id, status, created_at DESC);

-- Index for in-progress sessions (prevent concurrent counts on same zone)
CREATE INDEX idx_stock_count_sessions_in_progress
    ON stock_count_sessions(warehouse_id)
    WHERE status = 'in_progress'::VARCHAR;

-- Index for scheduled date (scheduling)
CREATE INDEX idx_stock_count_sessions_scheduled
    ON stock_count_sessions(organization_id, scheduled_date)
    WHERE scheduled_date IS NOT NULL;

-- Index for submitted but not yet approved (review queue)
CREATE INDEX idx_stock_count_sessions_submitted
    ON stock_count_sessions(organization_id, status)
    WHERE status = 'submitted'::VARCHAR;

COMMENT ON TABLE stock_count_sessions IS 'Cycle count session workflow: scheduled count → in_progress → submitted → approved → completed.';
COMMENT ON COLUMN stock_count_sessions.count_type  IS 'cycle_count=routine partial count, full_audit=complete warehouse, spot_check=quick check';
COMMENT ON COLUMN stock_count_sessions.zone_ids    IS 'Specific zones within the warehouse to include; NULL = all zones';
COMMENT ON COLUMN stock_count_sessions.variance_threshold_pct IS 'Flag for manager review if variance exceeds this percentage';