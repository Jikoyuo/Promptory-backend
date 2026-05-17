-- 013_create_product_bundles.sql
-- StockWise: Bundle / kit component relationships
-- When a bundle is sold, its component quantities are auto-deducted via application logic.

CREATE TABLE product_bundles (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    bundle_id         UUID          NOT NULL REFERENCES products(id),
    component_id      UUID          NOT NULL REFERENCES products(id),

    -- How many units of this component are needed per bundle unit
    quantity          NUMERIC(12,3) NOT NULL DEFAULT 1,

    -- Deduct setting: TRUE = auto-deduct component inventory when bundle is sold
    auto_deduct       BOOLEAN       NOT NULL DEFAULT TRUE,

    -- Allow substitution: substitute another product variant if this component is out of stock
    allow_substitution BOOLEAN      NOT NULL DEFAULT FALSE,
    substitute_variant_id UUID      REFERENCES product_variants(id),

    is_active         BOOLEAN       NOT NULL DEFAULT TRUE,

    created_by        UUID,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    CONSTRAINT product_bundles_bundle_component_unique
        UNIQUE (bundle_id, component_id)
);

-- Index for bundle lookup (which components does this bundle need?)
CREATE INDEX idx_product_bundles_bundle_id
    ON product_bundles(bundle_id)
    WHERE is_active = TRUE;

-- Index for component lookup (which bundles is this product a component of?)
CREATE INDEX idx_product_bundles_component_id
    ON product_bundles(component_id)
    WHERE is_active = TRUE;

-- Index for auto-deduct bundles (fulfillment job queries)
CREATE INDEX idx_product_bundles_auto_deduct
    ON product_bundles(bundle_id)
    WHERE auto_deduct = TRUE AND is_active = TRUE;

COMMENT ON TABLE product_bundles IS 'Bundle-to-component relationships for kit/sets management.';
COMMENT ON COLUMN product_bundles.auto_deduct IS 'When TRUE: auto-deduct component inventory on bundle sale (FR-6)';
COMMENT ON COLUMN product_bundles.quantity     IS 'Number of component units per bundle unit (e.g., 2x AA batteries per bundle)';
COMMENT ON COLUMN product_bundles.substitute_variant_id IS 'Fallback variant if primary component is out of stock (EC-3)';