-- 019_create_stock_adjustment_items.sql
-- StockWise: Stock adjustment line items with counted vs expected quantities

CREATE TABLE stock_adjustment_items (
    id                  UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    stock_adjustment_id UUID          NOT NULL REFERENCES stock_adjustments(id)
        ON DELETE CASCADE,

    product_id          UUID          NOT NULL,
    variant_id          UUID,

    -- Zone context
    zone_id             UUID,

    -- Quantity comparison
    expected_quantity   NUMERIC(12,3) NOT NULL DEFAULT 0,  -- From system
    counted_quantity     NUMERIC(12,3) NOT NULL DEFAULT 0,  -- Physical count

    -- Calculated adjustment
    adjustment_quantity NUMERIC(12,3) NOT NULL,  -- counted - expected (can be negative)
    unit_cost           NUMERIC(12,4),           -- Cost per unit for value calc
    line_value          NUMERIC(14,2),           -- adjustment_quantity * unit_cost

    -- Notes
    notes               TEXT,

    created_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for adjustment item listing
CREATE INDEX idx_stock_adjustment_items_adjustment_id
    ON stock_adjustment_items(stock_adjustment_id);

-- Index for product lookups within an adjustment
CREATE INDEX idx_stock_adjustment_items_product_id
    ON stock_adjustment_items(stock_adjustment_id, product_id);

-- Index for zone lookups
CREATE INDEX idx_stock_adjustment_items_zone_id
    ON stock_adjustment_items(stock_adjustment_id, zone_id)
    WHERE zone_id IS NOT NULL;

COMMENT ON TABLE stock_adjustment_items IS 'Line items for stock adjustments: expected vs counted quantity comparison.';
COMMENT ON COLUMN stock_adjustment_items.adjustment_quantity IS 'Positive = found (add to inventory), negative = missing (remove from inventory)';
COMMENT ON COLUMN stock_adjustment_items.line_value          IS 'Monetary value of the adjustment for audit and reporting';