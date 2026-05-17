-- 018_create_stock_adjustments.sql
-- StockWise: Stock adjustment with approval workflow
-- Adjustment progresses: pending → approved/rejected
-- When approved, stock movements are created and inventory is updated.

CREATE TABLE stock_adjustments (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL,

    -- Reference number
    adjustment_number VARCHAR(50)   NOT NULL,

    -- Warehouse context
    warehouse_id      UUID          NOT NULL,

    -- Adjustment reason category
    reason            VARCHAR(100)  NOT NULL,  -- 'cycle_count', 'damage', 'theft', 'expiry', 'return', 'found', 'correction'

    -- Workflow state
    status            adjustment_status NOT NULL DEFAULT 'pending'::adjustment_status,

    -- Totals
    total_count       INT           DEFAULT 0,
    total_value       NUMERIC(14,2) DEFAULT 0,

    -- Notes
    notes             TEXT,

    -- Approval
    requested_by      UUID          NOT NULL,
    reviewed_by       UUID,
    reviewed_at       TIMESTAMPTZ,
    review_notes      TEXT,

    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for org adjustment listing
CREATE INDEX idx_stock_adjustments_organization_id
    ON stock_adjustments(organization_id, created_at DESC);

-- Index for warehouse adjustments
CREATE INDEX idx_stock_adjustments_warehouse_id
    ON stock_adjustments(warehouse_id, status);

-- Index for status filtering
CREATE INDEX idx_stock_adjustments_status
    ON stock_adjustments(organization_id, status, created_at DESC);

-- Index for pending approval (reviewer queue)
CREATE INDEX idx_stock_adjustments_pending
    ON stock_adjustments(organization_id, status, created_at DESC)
    WHERE status = 'pending'::adjustment_status;

-- Index for adjustment number lookups
CREATE INDEX idx_stock_adjustments_number
    ON stock_adjustments(organization_id, adjustment_number);

-- Index for requester audit trail
CREATE INDEX idx_stock_adjustments_requested_by
    ON stock_adjustments(organization_id, requested_by, created_at DESC);

-- Index for reviewer audit trail
CREATE INDEX idx_stock_adjustments_reviewed_by
    ON stock_adjustments(organization_id, reviewed_by, created_at DESC)
    WHERE reviewed_by IS NOT NULL;

COMMENT ON TABLE stock_adjustments IS 'Stock adjustment header with approval workflow: pending → approved/rejected.';
COMMENT ON COLUMN stock_adjustments.reason        IS 'Category: cycle_count, damage, theft, expiry, return, found, correction';
COMMENT ON COLUMN stock_adjustments.status         IS 'pending=awaiting review, approved=applied to inventory, rejected=declined';
COMMENT ON COLUMN stock_adjustments.total_value     IS 'Net monetary value of adjustment (for audit and reporting)';