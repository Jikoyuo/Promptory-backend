-- 014_create_purchase_orders.sql
-- StockWise: Purchase order (PO) workflow
-- PO progresses through states: draft → sent → partial → received → cancelled

CREATE TABLE purchase_orders (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL REFERENCES organizations(id),
    warehouse_id      UUID          NOT NULL REFERENCES warehouses(id),

    -- PO reference numbers
    po_number         VARCHAR(50)   NOT NULL,
    external_ref      VARCHAR(255),  -- Supplier's PO number

    -- Supplier
    supplier_id       UUID          NOT NULL REFERENCES suppliers(id),

    -- Workflow state
    status            po_status     NOT NULL DEFAULT 'draft'::po_status,

    -- Dates
    order_date        DATE          NOT NULL DEFAULT CURRENT_DATE,
    expected_date     DATE,
    received_date     DATE,

    -- Financials
    subtotal          NUMERIC(14,2) DEFAULT 0,
    tax_amount        NUMERIC(14,2) DEFAULT 0,
    shipping_cost     NUMERIC(14,2) DEFAULT 0,
    total_amount      NUMERIC(14,2) DEFAULT 0,
    currency          VARCHAR(3)    DEFAULT 'USD',

    -- Approval workflow
    approved_by       UUID,
    approved_at       TIMESTAMPTZ,

    -- Notes
    internal_notes    TEXT,
    external_notes    TEXT,         -- Shared with supplier

    -- Delivery address override (if different from warehouse default)
    delivery_address  TEXT,

    -- Attachment URLs (e.g., signed PO PDF)
    attachments       TEXT[],

    created_by        UUID,
    updated_by        UUID,

    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    CONSTRAINT purchase_orders_org_po_number_unique UNIQUE (organization_id, po_number)
);

-- Index for org PO listing (paginated, sortable by date)
CREATE INDEX idx_purchase_orders_organization_id
    ON purchase_orders(organization_id, created_at DESC);

-- Index for warehouse PO lookups
CREATE INDEX idx_purchase_orders_warehouse_id
    ON purchase_orders(warehouse_id, status);

-- Index for supplier PO history
CREATE INDEX idx_purchase_orders_supplier_id
    ON purchase_orders(organization_id, supplier_id, created_at DESC);

-- Index for status filtering (dashboard counts)
CREATE INDEX idx_purchase_orders_status
    ON purchase_orders(organization_id, status, created_at DESC);

-- Index for PO number lookups
CREATE INDEX idx_purchase_orders_po_number
    ON purchase_orders(organization_id, po_number);

-- Index for expected date (delivery scheduling)
CREATE INDEX idx_purchase_orders_expected_date
    ON purchase_orders(organization_id, expected_date)
    WHERE expected_date IS NOT NULL;

COMMENT ON TABLE purchase_orders IS 'Purchase order header with workflow state: draft → sent → partial → received → cancelled.';
COMMENT ON COLUMN purchase_orders.status        IS 'draft=editable, sent=awaiting delivery, partial=some items received, received=fully received, cancelled';
COMMENT ON COLUMN purchase_orders.total_amount   IS 'Calculated from line items: subtotal + tax_amount + shipping_cost';