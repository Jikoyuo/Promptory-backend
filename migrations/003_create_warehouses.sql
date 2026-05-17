-- 003_create_warehouses.sql
-- StockWise: Multi-warehouse physical location management
-- Each warehouse belongs to one organization and can have zones for bin-level location tracking.

CREATE TABLE warehouses (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL REFERENCES organizations(id),

    name              VARCHAR(255)  NOT NULL,
    code              VARCHAR(20)   NOT NULL,
    description       TEXT,
    address           TEXT          NOT NULL,

    -- Geographic coordinates for map display / routing
    location          coordinates,

    -- Operating hours
    business_hours    business_hours[],

    -- Capacity limits
    capacity_units    NUMERIC(12,2),

    -- Default flag (each org must have exactly one default)
    is_default        BOOLEAN       NOT NULL DEFAULT FALSE,

    -- Status
    is_active         BOOLEAN       NOT NULL DEFAULT TRUE,

    -- Contact details
    contact_name      VARCHAR(255),
    contact_phone     VARCHAR(50),
    contact_email     VARCHAR(255),

    -- Soft delete
    deleted_at        TIMESTAMPTZ,

    created_by        UUID,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    -- Each org has exactly one default warehouse (partial unique constraint)
    CONSTRAINT warehouses_org_default_unique UNIQUE (organization_id) DEFERRABLE,
    CONSTRAINT warehouses_org_code_unique     UNIQUE (organization_id, code)
);

-- Index for org warehouse listing
CREATE INDEX idx_warehouses_organization_id ON warehouses(organization_id);

-- Index for active warehouse lookups (stock queries)
CREATE INDEX idx_warehouses_active ON warehouses(organization_id) WHERE is_active = TRUE AND deleted_at IS NULL;

-- Index for code lookups
CREATE INDEX idx_warehouses_code ON warehouses(organization_id, code);

-- Index for soft-delete cleanup
CREATE INDEX idx_warehouses_deleted_at ON warehouses(deleted_at) WHERE deleted_at IS NOT NULL;

COMMENT ON TABLE warehouses IS 'Physical warehouse / fulfillment center locations belonging to an organization.';
COMMENT ON COLUMN warehouses.is_default    IS 'Exactly one warehouse per org must be marked is_default=true';
COMMENT ON COLUMN warehouses.capacity_units IS 'Max storage capacity expressed in a configurable unit (pallets, sqm)';
COMMENT ON COLUMN warehouses.location      IS 'Geographic coordinates (lat/lng) and full address components';