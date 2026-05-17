-- 007_create_product_variants.sql
-- StockWise: Product variants (e.g., size/color combinations for the same product)
-- Each variant has its own SKU, barcode, price, and potentially different inventory.

CREATE TABLE product_variants (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id        UUID          NOT NULL REFERENCES products(id),

    sku               VARCHAR(100)  NOT NULL,
    barcode           VARCHAR(100),

    -- Variant attributes stored as JSONB for flexibility (e.g., {size: "XL", color: "red"})
    attributes        JSONB         NOT NULL DEFAULT '{}',

    -- Pricing (variant-specific; fallback to product-level defaults if null)
    unit_cost         NUMERIC(12,2),
    unit_price        NUMERIC(12,2),

    -- Inventory policy overrides
    reorder_point     NUMERIC(12,3),
    reorder_quantity  NUMERIC(12,3),

    -- Weight / dimensions (variant-specific overrides)
    weight_kg         NUMERIC(10,3),
    dimensions        JSONB,

    -- Image (specific to this variant; falls back to product-level images)
    image_url         VARCHAR(500),

    is_active         BOOLEAN       NOT NULL DEFAULT TRUE,

    deleted_at        TIMESTAMPTZ,

    created_by        UUID,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    CONSTRAINT product_variants_sku_unique UNIQUE (product_id, sku),
    CONSTRAINT product_variants_barcode_unique UNIQUE (product_id, barcode)
        DEFERRABLE INITIALLY DEFERRED
);

-- Index for product lookups (listing all variants of a product)
CREATE INDEX idx_product_variants_product_id ON product_variants(product_id);

-- Index for active variants
CREATE INDEX idx_product_variants_active ON product_variants(product_id) WHERE is_active = TRUE AND deleted_at IS NULL;

-- Index for SKU lookups
CREATE INDEX idx_product_variants_sku ON product_variants(product_id, sku);

-- Index for barcode lookups
CREATE INDEX idx_product_variants_barcode ON product_variants(product_id, barcode)
    WHERE barcode IS NOT NULL;

-- Index for attribute filtering (GIN for jsonb containment queries)
CREATE INDEX idx_product_variants_attributes ON product_variants USING GIN (attributes);

-- Index for soft-delete cleanup
CREATE INDEX idx_product_variants_deleted_at ON product_variants(deleted_at) WHERE deleted_at IS NOT NULL;

COMMENT ON TABLE product_variants IS 'Product variants: size/color/style combinations with their own SKU and inventory.';
COMMENT ON COLUMN product_variants.attributes IS 'Flexible key-value JSONB: {size: "XL", color: "red", ram: "16GB"}';
COMMENT ON COLUMN product_variants.reorder_point IS 'Variant-level override; NULL falls back to product.reorder_point';