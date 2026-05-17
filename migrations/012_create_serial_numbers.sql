-- 012_create_serial_numbers.sql
-- StockWise: Individual serial number tracking for serialized products
-- Each serial number represents one physical unit of a product.

CREATE TABLE serial_numbers (
    id              UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID          NOT NULL,

    -- Serial number string (barcode-value)
    serial_number   VARCHAR(255)  NOT NULL,

    -- Product / variant reference
    product_id      UUID          NOT NULL,
    variant_id      UUID,

    -- Current location
    warehouse_id    UUID          NOT NULL,
    zone_id         UUID,

    -- Movement reference
    movement_id     UUID          REFERENCES stock_movements(id),

    -- Batch / supplier info
    batch_number    VARCHAR(100),
    supplier_id     UUID,

    -- Cost basis at receipt
    unit_cost       NUMERIC(12,4),

    -- Status: available, sold, in_transit, reserved, damaged, expired
    status          serial_status NOT NULL DEFAULT 'available'::serial_status,

    -- Sale / order reference
    order_id        UUID,
    sold_at         TIMESTAMPTZ,

    -- Warranty / expiry
    warranty_end    TIMESTAMPTZ,
    expiry_date     TIMESTAMPTZ,

    -- Timestamps
    received_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    CONSTRAINT serial_numbers_org_serial_unique UNIQUE (organization_id, serial_number)
);

-- Index for serial number lookups
CREATE INDEX idx_serial_numbers_serial_number
    ON serial_numbers(organization_id, serial_number);

-- Index for product lookups
CREATE INDEX idx_serial_numbers_product_id
    ON serial_numbers(product_id, status)
    WHERE product_id IS NOT NULL;

-- Index for variant lookups
CREATE INDEX idx_serial_numbers_variant_id
    ON serial_numbers(variant_id)
    WHERE variant_id IS NOT NULL;

-- Index for warehouse lookups
CREATE INDEX idx_serial_numbers_warehouse_id
    ON serial_numbers(warehouse_id, status);

-- Index for status filtering
CREATE INDEX idx_serial_numbers_status
    ON serial_numbers(organization_id, status)
    WHERE status IS NOT NULL;

-- Index for sold / assigned serials
CREATE INDEX idx_serial_numbers_order
    ON serial_numbers(order_id)
    WHERE order_id IS NOT NULL;

-- Index for batch lookups
CREATE INDEX idx_serial_numbers_batch
    ON serial_numbers(batch_number)
    WHERE batch_number IS NOT NULL;

-- Index for expiring soon (alert job)
CREATE INDEX idx_serial_numbers_expiry
    ON serial_numbers(warehouse_id, expiry_date)
    WHERE expiry_date IS NOT NULL;

-- Index for received date range (warranty tracking)
CREATE INDEX idx_serial_numbers_received_at
    ON serial_numbers(organization_id, received_at DESC);

COMMENT ON TABLE serial_numbers IS 'Individual serial number tracking for serialized products.';
COMMENT ON COLUMN serial_numbers.serial_number IS 'Human-readable or barcode-scannable serial string (e.g., SN-2025-00001)';
COMMENT ON COLUMN serial_numbers.status         IS 'Lifecycle state: available=sellable, sold=assigned to order, in_transit, reserved, damaged, expired';
COMMENT ON COLUMN serial_numbers.order_id        IS 'Order this serial was assigned to; NULL if still in inventory';