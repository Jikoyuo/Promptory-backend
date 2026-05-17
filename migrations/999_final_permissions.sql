-- 999_final_permissions.sql
-- StockWise: Database role setup and access control grants
-- This migration runs LAST after all tables and types are created.

-- ============================================================
-- APPLICATION ROLES
-- ============================================================

-- Read-only role: for reporting, analytics, and read replicas
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'stockwise_readonly') THEN
        CREATE ROLE stockwise_readonly NOLOGIN;
    END IF;
END
$$;

-- Application role: used by the API service to read/write data
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'stockwise_app') THEN
        CREATE ROLE stockwise_app NOLOGIN;
    END IF;
END
$$;

-- Admin role: for migrations, schema changes, and data management
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'stockwise_admin') THEN
        CREATE ROLE stockwise_admin NOLOGIN;
    END IF;
END
$$;

-- ============================================================
-- SCHEMA-LEVEL GRANTS
-- ============================================================

-- Read-only: schema usage and select on all tables/views
GRANT USAGE ON SCHEMA public TO stockwise_readonly;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO stockwise_readonly;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO stockwise_readonly;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO stockwise_readonly;

-- Application: full DML on all tables; no DDL
GRANT USAGE ON SCHEMA public TO stockwise_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO stockwise_app;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO stockwise_app;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO stockwise_app;

-- Admin: everything including DDL and superuser capabilities
GRANT ALL PRIVILEGES ON SCHEMA public TO stockwise_admin;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO stockwise_admin;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO stockwise_admin;
GRANT ALL PRIVILEGES ON ALL FUNCTIONS IN SCHEMA public TO stockwise_admin;

-- ============================================================
-- COLUMN-LEVEL SECURITY (Row-Level Security readiness)
-- ============================================================

-- Mark that RLS should be applied when the app is multi-tenant-ready.
-- The following tables should have RLS enabled for org_id column filtering:
--   organizations, users, warehouses, warehouse_zones, categories,
--   products, product_variants, suppliers, supplier_products,
--   inventory, stock_movements, serial_numbers, product_bundles,
--   purchase_orders, purchase_order_items, stock_transfers,
--   stock_transfer_items, stock_adjustments, stock_adjustment_items,
--   audit_logs, alert_rules, notifications, websocket_sessions,
--   demand_forecast_snapshots, reorder_suggestions,
--   stock_count_sessions, stock_count_items, integrations,
--   integration_sync_logs, subscriptions

-- ============================================================
-- DEFAULT PRIVILEGES (apply to future tables)
-- ============================================================

-- Ensure all future tables created in public schema inherit grants
ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT ON TABLES TO stockwise_readonly;

ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO stockwise_app;

ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT ALL ON TABLES TO stockwise_admin;

ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT ALL ON SEQUENCES TO stockwise_app;

ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT ALL ON SEQUENCES TO stockwise_admin;

-- ============================================================
-- IMMUTABILITY ENFORCEMENT (application-layer)
-- ============================================================

-- NOTE: stock_movements and audit_logs are designed to be append-only.
-- Immutability must be enforced at the application layer (Go service):
--   - Migrate role should be restricted and never used in production.
--   - API service runs as stockwise_app which has no DDL privileges.
--   - For additional protection, create a rule to block updates/deletes:
--
--   CREATE RULE stock_movements_no_update AS ON UPDATE TO stock_movements DO INSTEAD NOTHING;
--   CREATE RULE stock_movements_no_delete AS ON DELETE TO stock_movements DO INSTEAD NOTHING;
--   CREATE RULE audit_logs_no_update   AS ON UPDATE TO audit_logs   DO INSTEAD NOTHING;
--   CREATE RULE audit_logs_no_delete   AS ON DELETE TO audit_logs   DO INSTEAD NOTHING;

COMMENT ON ROLE stockwise_readonly IS 'Read-only access: for BI tools, read replicas, and reporting users';
COMMENT ON ROLE stockwise_app      IS 'Application service account: used by the Go API service';
COMMENT ON ROLE stockwise_admin   IS 'Database administrator: for migrations, backups, and emergency access';