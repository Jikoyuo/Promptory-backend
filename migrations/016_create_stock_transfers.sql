-- 016_create_stock_transfers.sql
-- StockWise: Inter-warehouse stock transfers
-- Transfer progresses: draft → in_transit → partial → completed → cancelled

CREATE TABLE stock_transfers (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL,

    -- Reference number
    transfer_number   VARCHAR(50)   NOT NULL,

    -- Source and destination
    from_warehouse_id UUID          NOT NULL,
    to_warehouse_id   UUID          NOT NULL,

    -- Workflow state
    status            transfer_status NOT NULL DEFAULT 'draft'::transfer_status,

    -- Dates
    scheduled_date    DATE,
    shipped_date      DATE,
    received_date     DATE,

    -- Notes
    notes             TEXT,
    internal_notes    TEXT,

    -- Approval
    approved_by       UUID,
    approved_at       TIMESTAMPTZ,

    -- Cost tracking (shipping cost allocation)
    shipping_cost     NUMERIC(14,2) DEFAULT 0,

    -- Tracking info
    tracking_number   VARCHAR(255),

    created_by        UUID,
    updated_by        UUID,

    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for org transfer listing
CREATE INDEX idx_stock_transfers_organization_id
    ON stock_transfers(organization_id, created_at DESC);

-- Index for from/to warehouse filters
CREATE INDEX idx_stock_transfers_from_warehouse
    ON stock_transfers(organization_id, from_warehouse_id, created_at DESC);

CREATE INDEX idx_stock_transfers_to_warehouse
    ON stock_transfers(organization_id, to_warehouse_id, created_at DESC);

-- Index for status filtering
CREATE INDEX idx_stock_transfers_status
    ON stock_transfers(organization_id, status, created_at DESC);

-- Index for transfer number lookups
CREATE INDEX idx_stock_transfers_transfer_number
    ON stock_transfers(organization_id, transfer_number);

-- Index for scheduled date (shipping scheduler)
CREATE INDEX idx_stock_transfers_scheduled_date
    ON stock_transfers(organization_id, scheduled_date)
    WHERE scheduled_date IS NOT NULL;

-- Index for shipped/received date reports
CREATE INDEX idx_stock_transfers_shipped_date
    ON stock_transfers(organization_id, shipped_date)
    WHERE shipped_date IS NOT NULL;

COMMENT ON TABLE stock_transfers IS 'Inter-warehouse stock transfers: draft → in_transit → partial → completed → cancelled.';
COMMENT ON COLUMN stock_transfers.from_warehouse_id IS 'Origin warehouse; stock is deducted from this location';
COMMENT ON COLUMN stock_transfers.to_warehouse_id   IS 'Destination warehouse; stock is added to this location';
COMMENT ON COLUMN stock_transfers.status             IS 'draft=editable, in_transit=en route, partial=partially received, completed, cancelled';