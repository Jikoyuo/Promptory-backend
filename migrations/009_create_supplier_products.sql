-- 009_create_supplier_products.sql
-- StockWise: Supplier-product linking table with MOQ and pricing
-- Records which suppliers can supply which products at what price and lead time.

CREATE TABLE supplier_products (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    supplier_id       UUID          NOT NULL REFERENCES suppliers(id),
    product_id        UUID          NOT NULL REFERENCES products(id),

    -- Supplier's part number / SKU for this product
    supplier_sku      VARCHAR(255),
    supplier_barcode   VARCHAR(100),

    -- Pricing from this supplier
    unit_cost         NUMERIC(12,2) NOT NULL,

    -- Minimum order quantity
    moq               NUMERIC(12,3) NOT NULL DEFAULT 1,

    -- Lead time for this product from this supplier
    lead_time_days    INT,

    -- Currency for this pricing
    currency          VARCHAR(3)    DEFAULT 'USD',

    -- Is this the preferred supplier for this product?
    is_preferred      BOOLEAN       NOT NULL DEFAULT FALSE,

    -- Quantities for bulk pricing tiers
    bulk_pricing      JSONB         DEFAULT '[]',  -- [{min_qty: 100, unit_cost: 9.50}, ...]

    is_active         BOOLEAN       NOT NULL DEFAULT TRUE,

    deleted_at        TIMESTAMPTZ,

    created_by        UUID,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    CONSTRAINT supplier_products_supplier_product_unique
        UNIQUE (supplier_id, product_id)
);

-- Index for supplier lookups (which products can this supplier provide?)
CREATE INDEX idx_supplier_products_supplier_id ON supplier_products(supplier_id);

-- Index for product lookups (which suppliers can provide this product?)
CREATE INDEX idx_supplier_products_product_id ON supplier_products(product_id);

-- Index for preferred supplier lookup (fast path for PO creation)
CREATE INDEX idx_supplier_products_preferred
    ON supplier_products(product_id)
    WHERE is_preferred = TRUE AND is_active = TRUE AND deleted_at IS NULL;

-- Index for active supplier-product links
CREATE INDEX idx_supplier_products_active
    ON supplier_products(supplier_id)
    WHERE is_active = TRUE AND deleted_at IS NULL;

-- Index for soft-delete cleanup
CREATE INDEX idx_supplier_products_deleted_at ON supplier_products(deleted_at)
    WHERE deleted_at IS NOT NULL;

COMMENT ON TABLE supplier_products IS 'Many-to-many link between suppliers and products with pricing and MOQ.';
COMMENT ON COLUMN supplier_products.moq            IS 'Minimum order quantity from this supplier for this product';
COMMENT ON COLUMN supplier_products.bulk_pricing  IS 'Tiered pricing: [{min_qty: 100, unit_cost: 9.50}, ...]';
COMMENT ON COLUMN supplier_products.is_preferred   IS 'TRUE = use this supplier first when generating PO suggestions';