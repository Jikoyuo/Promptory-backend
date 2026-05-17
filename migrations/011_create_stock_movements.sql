-- 011_create_stock_movements.sql
-- StockWise: Immutable append-only audit trail for all inventory movements
-- This table is write-once. No UPDATE or DELETE is ever applied to it.
-- Use a trigger or application-level enforcement to maintain immutability.

CREATE TABLE stock_movements (
    id              UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID          NOT NULL,

    -- Movement identification
    movement_type   movement_type NOT NULL,
    reference_id    UUID,         -- PO ID, transfer ID, adjustment ID, order ID, etc.
    reference_type  VARCHAR(50),  -- 'purchase_order', 'stock_transfer', 'adjustment', 'sale', 'return'

    -- Source and destination
    product_id      UUID          NOT NULL,
    variant_id      UUID,
    warehouse_id    UUID,
    zone_id         UUID,

    -- For transfer movements, capture both sides
    from_warehouse_id UUID,
    from_zone_id      UUID,
    to_warehouse_id   UUID,
    to_zone_id        UUID,

    -- Quantity and cost
    quantity        NUMERIC(12,3) NOT NULL,
    unit_cost       NUMERIC(12,4),  -- Cost at time of movement (snapshot)

    -- Batch / serial
    batch_number    VARCHAR(100),
    serial_numbers  TEXT[],         -- Array of serial numbers for serialized movements

    -- Who and why
    reason          VARCHAR(255),
    notes           TEXT,
    performed_by    UUID,         -- user_id who initiated the movement

    -- Immutable timestamps
    occurred_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),  -- When the movement actually happened
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()  -- When this record was written

    -- No updated_at — rows are never modified
);

-- Index for time-range queries (dashboard, reporting)
CREATE INDEX idx_stock_movements_occurred_at
    ON stock_movements(organization_id, occurred_at DESC);

-- Index for product movement history
CREATE INDEX idx_stock_movements_product_id
    ON stock_movements(product_id, occurred_at DESC)
    WHERE product_id IS NOT NULL;

-- Index for variant movement history
CREATE INDEX idx_stock_movements_variant_id
    ON stock_movements(variant_id, occurred_at DESC)
    WHERE variant_id IS NOT NULL;

-- Index for warehouse movement summary
CREATE INDEX idx_stock_movements_warehouse_id
    ON stock_movements(organization_id, warehouse_id, occurred_at DESC)
    WHERE warehouse_id IS NOT NULL;

-- Index for movement type filtering (in/out/transfer)
CREATE INDEX idx_stock_movements_type
    ON stock_movements(organization_id, movement_type, occurred_at DESC);

-- Index for reference lookups (linking movement to source entity)
CREATE INDEX idx_stock_movements_reference
    ON stock_movements(reference_id, reference_type)
    WHERE reference_id IS NOT NULL;

-- Index for user audit trails
CREATE INDEX idx_stock_movements_performed_by
    ON stock_movements(organization_id, performed_by, occurred_at DESC)
    WHERE performed_by IS NOT NULL;

-- Index for serial number audit trail
CREATE INDEX idx_stock_movements_serial
    ON stock_movements USING GIN (serial_numbers)
    WHERE serial_numbers IS NOT NULL AND array_length(serial_numbers, 1) > 0;

COMMENT ON TABLE stock_movements IS 'Immutable append-only audit trail for all inventory movements.';
COMMENT ON COLUMN stock_movements.reference_type IS 'Helps filter by source entity: purchase_order, stock_transfer, stock_adjustment, sale, return';
COMMENT ON COLUMN stock_movements.occurred_at    IS 'Business event timestamp (may differ from created_at due to batch processing)';
COMMENT ON COLUMN stock_movements.serial_numbers IS 'For serialized products: array of individual serial numbers moved';
COMMENT ON TABLE stock_movements IS 'Append-only — no UPDATE or DELETE triggers are permitted on this table.';