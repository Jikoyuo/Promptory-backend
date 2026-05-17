-- 020_create_audit_logs.sql
-- StockWise: Immutable audit log for all entity changes
-- Tracks old_values, new_values, and computed diff for compliance and debugging.

CREATE TABLE audit_logs (
    id              UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID          NOT NULL,

    -- Entity being audited
    entity_type     VARCHAR(100)  NOT NULL,  -- 'products', 'inventory', 'users', etc.
    entity_id       UUID          NOT NULL,

    -- Action performed
    action          VARCHAR(20)   NOT NULL,  -- 'create', 'update', 'delete', 'restore'

    -- Who performed the action
    actor_id        UUID,
    actor_type      VARCHAR(50)   DEFAULT 'user',  -- 'user', 'system', 'api_key'
    ip_address      INET,

    -- Change payload as JSONB for flexibility
    old_values      JSONB,
    new_values      JSONB,
    diff            JSONB,  -- Computed diff: [{field, old, new}, ...]

    -- Context
    reason          VARCHAR(255),
    metadata        JSONB         DEFAULT '{}',  -- Extra context: request_id, job_id, etc.

    -- Immutable timestamps (no updated_at — audit entries are never modified)
    occurred_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

-- Index for entity lookup (e.g., all changes to a specific product)
CREATE INDEX idx_audit_logs_entity
    ON audit_logs(organization_id, entity_type, entity_id, occurred_at DESC);

-- Index for actor audit trails (e.g., all changes made by a specific user)
CREATE INDEX idx_audit_logs_actor
    ON audit_logs(organization_id, actor_id, occurred_at DESC)
    WHERE actor_id IS NOT NULL;

-- Index for organization-level audit queries
CREATE INDEX idx_audit_logs_organization_id
    ON audit_logs(organization_id, occurred_at DESC);

-- Index for action type filtering
CREATE INDEX idx_audit_logs_action
    ON audit_logs(organization_id, action, occurred_at DESC);

-- Index for time-range retention enforcement (partition pruning)
CREATE INDEX idx_audit_logs_occurred_at
    ON audit_logs(occurred_at DESC);

-- Index for JSONB metadata queries (request_id, job_id lookups)
CREATE INDEX idx_audit_logs_metadata
    ON audit_logs USING GIN (metadata);

-- Index for old/new values diff queries (advanced filtering)
CREATE INDEX idx_audit_logs_diff
    ON audit_logs USING GIN (diff);

COMMENT ON TABLE audit_logs IS 'Immutable audit trail for all entity changes with old/new values and computed diff.';
COMMENT ON COLUMN audit_logs.diff       IS 'Computed field-level diff: [{field: "name", old: "X", new: "Y"}, ...]';
COMMENT ON COLUMN audit_logs.actor_type  IS 'user=human, system=background job, api_key=external integration';
COMMENT ON COLUMN audit_logs.metadata   IS 'Request context: {request_id, job_id, trigger_type, ...}';