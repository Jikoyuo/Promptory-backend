-- 006_create_products.sql
-- StockWise: Core product catalog table
-- Supports simple products, variants (size/color), bundles, and custom attributes.

CREATE TABLE products (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL REFERENCES organizations(id),
    category_id       UUID          REFERENCES categories(id),

    sku               VARCHAR(100)  NOT NULL,
    barcode           VARCHAR(100),
    name              VARCHAR(255)  NOT NULL,
    description       TEXT,

    -- Product type flags
    is_serialized     BOOLEAN       NOT NULL DEFAULT FALSE,  -- Each unit has a serial number
    is_bundle         BOOLEAN       NOT NULL DEFAULT FALSE,  -- This product is a bundle/kit
    is_active         BOOLEAN       NOT NULL DEFAULT TRUE,

    -- Physical / commercial properties
    unit_of_measure   VARCHAR(20)   NOT NULL DEFAULT 'unit',
    weight_kg         NUMERIC(10,3),
    dimensions        JSONB,        -- {length, width, height, unit}

    -- Pricing
    unit_cost         NUMERIC(12,2),
    unit_price        NUMERIC(12,2),

    -- Inventory policy defaults
    reorder_point     NUMERIC(12,3) DEFAULT 0,
    reorder_quantity  NUMERIC(12,3) DEFAULT 0,
    lead_time_days    INT           DEFAULT 0,

    -- Lifecycle
    min_stock_level   NUMERIC(12,3) DEFAULT 0,
    max_stock_level   NUMERIC(12,3),

    -- Status tracking
    discontinued_at   TIMESTAMPTZ,
    eol_announced_at  TIMESTAMPTZ,

    -- Images (array of URLs)
    images            TEXT[],

    -- Flexible custom attributes (JSONB for ERP/CMS schema flexibility)
    -- Example: {color: "red", material: "cotton", season: "SS2025"}
    custom_attributes JSONB         NOT NULL DEFAULT '{}',

    -- Supplier defaults (first preference)
    default_supplier_id UUID       REFERENCES suppliers(id),

    -- Soft delete
    deleted_at        TIMESTAMPTZ,

    -- Metadata
    created_by        UUID,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    CONSTRAINT products_org_sku_unique UNIQUE (organization_id, sku),
    CONSTRAINT products_org_barcode_unique UNIQUE (organization_id, barcode)
        DEFERRABLE INITIALLY DEFERRED  -- Barcode may be null
);

-- Index for org product listing
CREATE INDEX idx_products_organization_id ON products(organization_id);

-- Index for category lookups
CREATE INDEX idx_products_category_id ON products(category_id) WHERE category_id IS NOT NULL;

-- Index for active product lookups
CREATE INDEX idx_products_active ON products(organization_id) WHERE is_active = TRUE AND deleted_at IS NULL;

-- Index for SKU lookups (barcode scanner)
CREATE INDEX idx_products_sku ON products(organization_id, sku);

-- Index for barcode lookups
CREATE INDEX idx_products_barcode ON products(organization_id, barcode)
    WHERE barcode IS NOT NULL;

-- Index for serialized product fast path (serial tracking queries)
CREATE INDEX idx_products_serialized ON products(organization_id)
    WHERE is_serialized = TRUE AND deleted_at IS NULL;

-- Index for bundle product fast path
CREATE INDEX idx_products_bundle ON products(organization_id)
    WHERE is_bundle = TRUE AND deleted_at IS NULL;

-- Index for custom attribute filtering (GIN for jsonb containment queries)
CREATE INDEX idx_products_custom_attributes ON products USING GIN (custom_attributes);

-- Index for soft-delete cleanup
CREATE INDEX idx_products_deleted_at ON products(deleted_at) WHERE deleted_at IS NOT NULL;

-- Index for low-stock alert scans
CREATE INDEX idx_products_reorder_point ON products(organization_id, reorder_point)
    WHERE deleted_at IS NULL;

COMMENT ON TABLE products IS 'Core product catalog: simple products, variants, bundles, and custom attributes.';
COMMENT ON COLUMN products.is_serialized    IS 'TRUE = each unit tracked individually via serial_numbers table';
COMMENT ON COLUMN products.is_bundle        IS 'TRUE = this product is a bundle/kit whose components are tracked separately';
COMMENT ON COLUMN products.custom_attributes IS 'Flexible JSONB column for ERP/CMS fields: material, season, etc.';
COMMENT ON COLUMN products.unit_of_measure  IS 'unit, kg, liter, meter, box, pallet — used in inventory and orders';