-- 010_create_inventory.sql
-- StockWise: Core inventory tracking table
-- Tracks quantity_on_hand per product+variant+warehouse+zone combination.
-- UNIQUE constraint ensures one row per location slot.

CREATE TABLE inventory (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),

    -- Location: product + variant + warehouse + zone
    product_id        UUID          NOT NULL REFERENCES products(id),
    variant_id        UUID          REFERENCES product_variants(id),
    warehouse_id      UUID          NOT NULL REFERENCES warehouses(id),
    zone_id           UUID          REFERENCES warehouse_zones(id),

    -- Quantities
    quantity_on_hand  NUMERIC(12,3) NOT NULL DEFAULT 0,
    reserved_quantity NUMERIC(12,3) NOT NULL DEFAULT 0,
    in_transit_quantity NUMERIC(12,3) NOT NULL DEFAULT 0,
    damaged_quantity  NUMERIC(12,3) NOT NULL DEFAULT 0,

    -- Cost basis
    average_cost      NUMERIC(12,4) DEFAULT 0,

    -- FIFO batch tracking (for cost-sensitive products)
    batch_number      VARCHAR(100),
    expiry_date       TIMESTAMPTZ,

    -- Soft delete
    deleted_at        TIMESTAMPTZ,

    created_by        UUID,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    -- One row per (product, variant, warehouse, zone) location slot
    CONSTRAINT inventory_location_unique
        UNIQUE (product_id, variant_id, warehouse_id, zone_id),

    -- Reserved cannot exceed on-hand
    CONSTRAINT inventory_reserved_not_exceed_onhand
        CHECK (reserved_quantity <= quantity_on_hand)
);

-- Primary lookup index: product + warehouse (most common query pattern)
CREATE INDEX idx_inventory_product_warehouse
    ON inventory(product_id, warehouse_id)
    WHERE deleted_at IS NULL;

-- Index for variant lookups
CREATE INDEX idx_inventory_variant_id
    ON inventory(variant_id)
    WHERE variant_id IS NOT NULL AND deleted_at IS NULL;

-- Index for zone lookups
CREATE INDEX idx_inventory_zone_id
    ON inventory(zone_id)
    WHERE zone_id IS NOT NULL AND deleted_at IS NULL;

-- Index for warehouse inventory listing
CREATE INDEX idx_inventory_warehouse_id
    ON inventory(warehouse_id)
    WHERE deleted_at IS NULL;

-- Index for low-stock alert scans
CREATE INDEX idx_inventory_low_stock
    ON inventory(warehouse_id, quantity_on_hand)
    WHERE deleted_at IS NULL;

-- Index for batch/serial queries
CREATE INDEX idx_inventory_batch
    ON inventory(product_id, batch_number)
    WHERE batch_number IS NOT NULL;

-- Index for soft-delete cleanup
CREATE INDEX idx_inventory_deleted_at
    ON inventory(deleted_at)
    WHERE deleted_at IS NOT NULL;

-- Index for reserved quantity reservation
CREATE INDEX idx_inventory_reserved
    ON inventory(product_id, warehouse_id, reserved_quantity)
    WHERE reserved_quantity > 0 AND deleted_at IS NULL;

COMMENT ON TABLE inventory IS 'Core inventory tracking: quantity per product+variant+warehouse+zone.';
COMMENT ON COLUMN inventory.variant_id       IS 'NULL = aggregate across all variants of this product';
COMMENT ON COLUMN inventory.zone_id           IS 'NULL = warehouse-level aggregate (no bin-level tracking)';
COMMENT ON COLUMN inventory.reserved_quantity IS 'Locked for orders but not yet shipped; prevents overselling';
COMMENT ON COLUMN inventory.average_cost       IS 'Weighted average cost; updated on every receipt of goods';
COMMENT ON COLUMN inventory.batch_number       IS 'Supplier lot/batch number for traceability (FIFO)';
COMMENT ON COLUMN inventory.expiry_date        IS 'Per-batch expiry date for expiry alerts';