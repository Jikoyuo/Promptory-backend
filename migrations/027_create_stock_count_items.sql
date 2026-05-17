-- 027_create_stock_count_items.sql
-- StockWise: Stock count line items — expected vs actual counted quantities

CREATE TABLE stock_count_items (
    id                  UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    stock_count_session_id UUID       NOT NULL REFERENCES stock_count_sessions(id)
        ON DELETE CASCADE,

    product_id          UUID          NOT NULL,
    variant_id          UUID,
    zone_id             UUID,

    -- Quantities
    expected_quantity   NUMERIC(12,3) NOT NULL,  -- System inventory at count start
    counted_quantity    NUMERIC(12,3),            -- Physical count (NULL until counted)
    variance_quantity   NUMERIC(12,3),           -- counted - expected

    -- Variance type
    variance_type       VARCHAR(30),  -- 'over', 'under', 'exact', 'not_found'

    -- Count metadata
    counted_by         UUID,
    counted_at         TIMESTAMPTZ,
    recount_quantity   NUMERIC(12,3),  -- Second count if variance detected
    recount_by         UUID,
    recount_at         TIMESTAMPTZ,

    -- Unit cost for value variance
    unit_cost          NUMERIC(12,4),

    -- Resolution
    resolution_status   VARCHAR(20)  DEFAULT 'pending'::VARCHAR,  -- 'pending', 'accepted', 'recounted', 'escalated'
    resolution_notes    TEXT,
    resolved_by        UUID,
    resolved_at        TIMESTAMPTZ,

    -- Adjustment created from this count item
    stock_adjustment_id UUID,

    notes               TEXT,

    created_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for session item listing
CREATE INDEX idx_stock_count_items_session
    ON stock_count_items(stock_count_session_id);

-- Index for product lookups within a session
CREATE INDEX idx_stock_count_items_product
    ON stock_count_items(stock_count_session_id, product_id);

-- Index for zone lookups
CREATE INDEX idx_stock_count_items_zone
    ON stock_count_items(stock_count_session_id, zone_id)
    WHERE zone_id IS NOT NULL;

-- Index for variance filtering (discrepancy review)
CREATE INDEX idx_stock_count_items_variance
    ON stock_count_items(stock_count_session_id, variance_type)
    WHERE variance_type IS NOT NULL;

-- Index for items not yet counted
CREATE INDEX idx_stock_count_items_pending
    ON stock_count_items(stock_count_session_id)
    WHERE counted_quantity IS NULL;

-- Index for resolution tracking
CREATE INDEX idx_stock_count_items_resolution
    ON stock_count_items(stock_count_session_id, resolution_status)
    WHERE resolution_status != 'pending'::VARCHAR;

-- Index for adjustment linkage
CREATE INDEX idx_stock_count_items_adjustment
    ON stock_count_items(stock_adjustment_id)
    WHERE stock_adjustment_id IS NOT NULL;

COMMENT ON TABLE stock_count_items IS 'Stock count line items: expected vs actual physical count with variance tracking.';
COMMENT ON COLUMN stock_count_items.variance_type  IS 'over=system undercounted, under=system overcounted, exact=match, not_found=no inventory';
COMMENT ON COLUMN stock_count_items.recount_quantity IS 'Second physical count when variance detected; used to confirm discrepancy';
COMMENT ON COLUMN stock_count_items.resolution_status IS 'pending=awaiting review, accepted=adjustment created, recounted=verified, escalated=manager review';