-- 008_create_suppliers.sql
-- StockWise: Supplier/vendor management
-- Suppliers provide products via purchase orders and have lead-time and reliability tracking.

CREATE TABLE suppliers (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL REFERENCES organizations(id),

    name              VARCHAR(255)  NOT NULL,
    code              VARCHAR(50)   NOT NULL,
    contact_name      VARCHAR(255),
    contact_phone     VARCHAR(50),
    contact_email     VARCHAR(255),

    -- Address
    address           TEXT,
    city              VARCHAR(100),
    state             VARCHAR(100),
    postal_code       VARCHAR(20),
    country           CHAR(2)       DEFAULT 'ID',

    -- Lead time and reliability
    lead_time_days    INT           NOT NULL DEFAULT 7,
    reliability_score NUMERIC(5,2)  DEFAULT 100.00,  -- 0-100 score based on on-time delivery

    -- Payment terms
    payment_terms     VARCHAR(100),  -- e.g., 'NET30', 'NET60', 'COD'
    tax_id            VARCHAR(50),

    -- Minimum order value
    minimum_order_value NUMERIC(12,2) DEFAULT 0,

    -- Rating / notes
    rating            NUMERIC(2,1),  -- 1-5 stars
    notes             TEXT,

    -- Active status
    is_active         BOOLEAN       NOT NULL DEFAULT TRUE,

    deleted_at        TIMESTAMPTZ,

    created_by        UUID,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    CONSTRAINT suppliers_org_code_unique UNIQUE (organization_id, code)
);

-- Index for org supplier listing
CREATE INDEX idx_suppliers_organization_id ON suppliers(organization_id);

-- Index for active suppliers
CREATE INDEX idx_suppliers_active ON suppliers(organization_id) WHERE is_active = TRUE AND deleted_at IS NULL;

-- Index for code lookups
CREATE INDEX idx_suppliers_code ON suppliers(organization_id, code);

-- Index for reliability ranking (supplier selection)
CREATE INDEX idx_suppliers_reliability ON suppliers(organization_id, reliability_score DESC)
    WHERE is_active = TRUE AND deleted_at IS NULL;

-- Index for soft-delete cleanup
CREATE INDEX idx_suppliers_deleted_at ON suppliers(deleted_at) WHERE deleted_at IS NOT NULL;

COMMENT ON TABLE suppliers IS 'Supplier/vendor records for purchase order sourcing and lead-time tracking.';
COMMENT ON COLUMN suppliers.reliability_score IS 'Calculated from on-time delivery percentage over rolling 90-day window';
COMMENT ON COLUMN suppliers.lead_time_days     IS 'Average lead time in days; used in reorder suggestion calculations';
COMMENT ON COLUMN suppliers.country             IS 'ISO 3166-1 alpha-2 country code (default: ID for Indonesia)';