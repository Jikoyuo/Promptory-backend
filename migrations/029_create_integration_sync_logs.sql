-- 029_create_integration_sync_logs.sql
-- StockWise: Integration sync history for debugging and monitoring
-- Logs every sync run with success/failure counts and detailed per-entity errors.

CREATE TABLE integration_sync_logs (
    id                UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id   UUID          NOT NULL,

    integration_id    UUID          NOT NULL REFERENCES integrations(id),

    -- Sync run metadata
    sync_type         VARCHAR(30)   NOT NULL,  -- 'inventory', 'product', 'order', 'full'
    direction         VARCHAR(20)   NOT NULL,  -- 'push', 'pull', 'bidirectional'

    -- Timing
    started_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    completed_at      TIMESTAMPTZ,

    -- Counts
    entities_processed INT          DEFAULT 0,
    entities_created   INT          DEFAULT 0,
    entities_updated   INT          DEFAULT 0,
    entities_deleted   INT          DEFAULT 0,
    entities_failed    INT          DEFAULT 0,

    -- Result
    status            sync_status   NOT NULL DEFAULT 'syncing'::sync_status,
    error_message     TEXT,
    error_code        VARCHAR(50),

    -- Per-entity errors (up to 100 detailed errors per sync run)
    errors            JSONB         DEFAULT '[]',  -- [{entity_id, entity_type, error, timestamp}, ...]

    -- External reference
    external_job_id   VARCHAR(255),  -- Platform's job/batch ID for reference

    -- Pagination tracking (for large syncs)
    cursor            JSONB         DEFAULT '{}',  -- {last_id, last_sync_time, ...}

    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Index for integration sync history
CREATE INDEX idx_integration_sync_logs_integration_id
    ON integration_sync_logs(integration_id, started_at DESC);

-- Index for org sync history
CREATE INDEX idx_integration_sync_logs_org
    ON integration_sync_logs(organization_id, started_at DESC);

-- Index for status filtering (failed sync alerts)
CREATE INDEX idx_integration_sync_logs_status
    ON integration_sync_logs(integration_id, status, started_at DESC);

-- Index for recent sync runs (dashboard)
CREATE INDEX idx_integration_sync_logs_recent
    ON integration_sync_logs(organization_id, started_at DESC)
    LIMIT 100;

-- Index for error lookups
CREATE INDEX idx_integration_sync_logs_errors
    ON integration_sync_logs(integration_id)
    WHERE status = 'failed'::sync_status;

-- Index for sync type filtering
CREATE INDEX idx_integration_sync_logs_type
    ON integration_sync_logs(integration_id, sync_type, started_at DESC);

-- Index for external job reference
CREATE INDEX idx_integration_sync_logs_external_job
    ON integration_sync_logs(integration_id, external_job_id)
    WHERE external_job_id IS NOT NULL;

COMMENT ON TABLE integration_sync_logs IS 'Integration sync history: per-run success/failure counts and detailed error logs.';
COMMENT ON COLUMN integration_sync_logs.errors  IS 'Detailed per-entity errors capped at 100 entries to prevent unbounded JSONB growth';
COMMENT ON COLUMN integration_sync_logs.cursor  IS 'Pagination cursor for incremental syncs: {last_id, last_modified_at, ...}';