-- 017_create_stock_transfer_items.sql
-- StockWise: Stock transfer line items
-- Each item tracks how many units are transferred and how many were received.

CREATE TABLE stock_transfer_items (
    id                  UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    stock_transfer_id    UUID          NOT NULL REFERENCES stock_transfers(id)
        ON DELETE CASCADE,

    product_id          UUID          NOT NULL,
    variant_id          UUID,

    -- Zone transfer (optional: specific zone in source/destination)
    from_zone_id        UUID,
    to_zone_id          UUID,

    -- Quantities
    quantity_sent        NUMERIC(12,3) NOT NULL,
    quantity_received    NUMERIC(12,3) NOT NULL DEFAULT 0,

    -- Per-item cost (for cost allocation)
    unit_cost           NUMERIC(12,4),

    -- Status per line
    is_complete         BOOLEAN       NOT NULL DEFAULT FALSE,

    -- Notes / discrepancy
    notes               TEXT,

    created_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for transfer item listing
CREATE INDEX idx_stock_transfer_items_transfer_id
    ON stock_transfer_items(stock_transfer_id);

-- Index for product lookups within a transfer
CREATE INDEX idx_stock_transfer_items_product_id
    ON stock_transfer_items(stock_transfer_id, product_id);

-- Index for partial receipt queries
CREATE INDEX idx_stock_transfer_items_partial
    ON stock_transfer_items(stock_transfer_id)
    WHERE quantity_received > 0 AND quantity_received < quantity_sent;

-- Index for outstanding transfers (items not yet fully received)
CREATE INDEX idx_stock_transfer_items_outstanding
    ON stock_transfer_items(stock_transfer_id)
    WHERE is_complete = FALSE;

COMMENT ON TABLE stock_transfer_items IS 'Line items on a stock transfer with sent and received quantities.';
COMMENT ON COLUMN stock_transfer_items.quantity_sent     IS 'Quantity shipped from source warehouse';
COMMENT ON COLUMN stock_transfer_items.quantity_received  IS 'Quantity confirmed received at destination';
COMMENT ON COLUMN stock_transfer_items.is_complete        IS 'TRUE when quantity_received >= quantity_sent';