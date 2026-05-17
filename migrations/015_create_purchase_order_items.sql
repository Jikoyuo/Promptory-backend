-- 015_create_purchase_order_items.sql
-- StockWise: Purchase order line items
-- Each item links to a product (optionally a variant) with ordered quantity and pricing.

CREATE TABLE purchase_order_items (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    purchase_order_id UUID          NOT NULL REFERENCES purchase_orders(id)
        ON DELETE CASCADE,

    product_id        UUID          NOT NULL REFERENCES products(id),
    variant_id        UUID          REFERENCES product_variants(id),

    -- Supplier's product info
    supplier_sku      VARCHAR(255),
    supplier_barcode  VARCHAR(100),

    -- Quantities
    ordered_quantity  NUMERIC(12,3) NOT NULL,
    received_quantity NUMERIC(12,3) NOT NULL DEFAULT 0,
    rejected_quantity NUMERIC(12,3) NOT NULL DEFAULT 0,

    -- Pricing
    unit_cost         NUMERIC(12,4) NOT NULL,
    line_total        NUMERIC(14,2) NOT NULL DEFAULT 0,
    currency          VARCHAR(3)    DEFAULT 'USD',

    -- Delivery status
    is_complete       BOOLEAN       NOT NULL DEFAULT FALSE,

    -- Notes
    notes             TEXT,

    -- Rejection reason (if rejected_quantity > 0)
    rejection_reason  TEXT,

    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for PO item listing (per purchase order)
CREATE INDEX idx_purchase_order_items_purchase_order_id
    ON purchase_order_items(purchase_order_id);

-- Index for product lookups (which POs include this product?)
CREATE INDEX idx_purchase_order_items_product_id
    ON purchase_order_items(product_id)
    WHERE purchase_order_id IN (
        SELECT id FROM purchase_orders WHERE status NOT IN ('received', 'cancelled')
    );

-- Index for variant lookups
CREATE INDEX idx_purchase_order_items_variant_id
    ON purchase_order_items(variant_id)
    WHERE variant_id IS NOT NULL;

-- Index for partial receipt queries
CREATE INDEX idx_purchase_order_items_partial
    ON purchase_order_items(purchase_order_id)
    WHERE received_quantity > 0 AND received_quantity < ordered_quantity;

-- Index for outstanding quantities
CREATE INDEX idx_purchase_order_items_outstanding
    ON purchase_order_items(purchase_order_id)
    WHERE is_complete = FALSE;

COMMENT ON TABLE purchase_order_items IS 'Line items on a purchase order with ordered and received quantities.';
COMMENT ON COLUMN purchase_order_items.received_quantity  IS 'Running total of goods received against this line';
COMMENT ON COLUMN purchase_order_items.rejected_quantity   IS 'Quantity rejected during QC (may trigger a return)';
COMMENT ON COLUMN purchase_order_items.is_complete        IS 'TRUE when received_quantity >= ordered_quantity';