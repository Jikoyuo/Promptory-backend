-- 004_create_warehouse_zones.sql
-- StockWise: Warehouse zone hierarchy
-- Supports aisle → rack → bin level location tracking for precise inventory placement.

CREATE TABLE warehouse_zones (
    id              UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    warehouse_id    UUID          NOT NULL REFERENCES warehouses(id),
    organization_id UUID          NOT NULL REFERENCES organizations(id),

    name            VARCHAR(255)  NOT NULL,
    code            VARCHAR(50)   NOT NULL,

    -- Zone hierarchy levels
    level           VARCHAR(20)   NOT NULL,  -- 'aisle' | 'rack' | 'bin' | 'floor' | 'section'
    parent_id       UUID          REFERENCES warehouse_zones(id),  -- self-reference for hierarchy

    -- Zone characteristics
    zone_type       VARCHAR(50),  -- 'storage' | 'receiving' | 'shipping' | 'staging' | 'quarantine'
    temperature_control VARCHAR(20),  -- 'ambient' | 'chilled' | 'frozen' | 'climate_controlled'

    -- Capacity
    max_capacity    NUMERIC(12,2),
    current_utilization NUMERIC(12,2) DEFAULT 0,

    -- Picking optimization
    pick_priority   INT           DEFAULT 0,  -- Higher = picked first
    is_active       BOOLEAN       NOT NULL DEFAULT TRUE,

    deleted_at      TIMESTAMPTZ,

    created_by      UUID,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    CONSTRAINT warehouse_zones_org_warehouse_code_unique
        UNIQUE (organization_id, warehouse_id, code)
);

-- Index for zone lookups within a warehouse
CREATE INDEX idx_warehouse_zones_warehouse_id ON warehouse_zones(warehouse_id);

-- Index for hierarchy traversal (parent lookups)
CREATE INDEX idx_warehouse_zones_parent_id ON warehouse_zones(parent_id) WHERE parent_id IS NOT NULL;

-- Index for org-scoped zone searches
CREATE INDEX idx_warehouse_zones_organization_id ON warehouse_zones(organization_id);

-- Index for active zones only
CREATE INDEX idx_warehouse_zones_active ON warehouse_zones(warehouse_id) WHERE is_active = TRUE AND deleted_at IS NULL;

-- Index for soft-delete cleanup
CREATE INDEX idx_warehouse_zones_deleted_at ON warehouse_zones(deleted_at) WHERE deleted_at IS NOT NULL;

COMMENT ON TABLE warehouse_zones IS 'Warehouse zone hierarchy: aisle > rack > bin for precise inventory placement.';
COMMENT ON COLUMN warehouse_zones.level         IS 'Zone granularity level within the warehouse';
COMMENT ON COLUMN warehouse_zones.parent_id      IS 'Self-referencing parent for hierarchy (aisle contains racks, rack contains bins)';
COMMENT ON COLUMN warehouse_zones.temperature_control IS 'Required for cold-chain inventory (food, pharma)';