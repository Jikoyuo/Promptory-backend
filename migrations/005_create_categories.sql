-- 005_create_categories.sql
-- StockWise: Product category taxonomy with self-referencing hierarchy

CREATE TABLE categories (
    id              UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID          NOT NULL REFERENCES organizations(id),

    name            VARCHAR(255)  NOT NULL,
    slug            CITEXT        NOT NULL,

    -- Hierarchy support (parent category, supports multi-level)
    parent_id       UUID          REFERENCES categories(id),
    depth           INT           NOT NULL DEFAULT 0,  -- Root = 0

    -- Category metadata
    description     TEXT,
    icon_url        VARCHAR(500),
    color           VARCHAR(7),   -- Hex color code for UI

    -- Category-level defaults (inherited by products if not overridden)
    default_reorder_point    NUMERIC(12,3),
    default_lead_time_days   INT,

    is_active       BOOLEAN       NOT NULL DEFAULT TRUE,

    sort_order      INT           NOT NULL DEFAULT 0,

    deleted_at      TIMESTAMPTZ,

    created_by      UUID,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    CONSTRAINT categories_org_slug_unique UNIQUE (organization_id, slug)
);

-- Index for org category listing (ordered by sort_order)
CREATE INDEX idx_categories_organization_id ON categories(organization_id);

-- Index for parent lookups (building the tree)
CREATE INDEX idx_categories_parent_id ON categories(parent_id) WHERE parent_id IS NOT NULL;

-- Index for slug lookups
CREATE INDEX idx_categories_slug ON categories(organization_id, slug);

-- Index for active categories
CREATE INDEX idx_categories_active ON categories(organization_id) WHERE is_active = TRUE AND deleted_at IS NULL;

-- Index for soft-delete cleanup
CREATE INDEX idx_categories_deleted_at ON categories(deleted_at) WHERE deleted_at IS NOT NULL;

COMMENT ON TABLE categories IS 'Self-referencing product category taxonomy supporting unlimited hierarchy depth.';
COMMENT ON COLUMN categories.depth           IS 'Nesting depth: 0 = root, 1 = sub-category, 2 = sub-sub-category';
COMMENT ON COLUMN categories.default_reorder_point IS 'Used when a new product is created in this category without specifying one';
COMMENT ON COLUMN categories.slug            IS 'URL-safe identifier; unique within an organization';