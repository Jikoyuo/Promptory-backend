-- 000_types.sql
-- StockWise: Centralized type definitions
-- All enums and composite types used across the system. Must be applied before any table migrations.

-- ============================================================
-- ENUM TYPES
-- ============================================================

-- Organization subscription plan
CREATE TYPE plan_type AS ENUM ('free', 'starter', 'pro', 'enterprise');

-- Organization subscription status
CREATE TYPE subscription_status AS ENUM ('active', 'trialing', 'past_due', 'cancelled', 'unpaid', 'paused');

-- User role within an organization
CREATE TYPE user_role AS ENUM ('owner', 'admin', 'staff', 'viewer');

-- Serial number lifecycle status
CREATE TYPE serial_status AS ENUM ('available', 'sold', 'in_transit', 'reserved', 'damaged', 'expired');

-- Purchase order workflow state
CREATE TYPE po_status AS ENUM ('draft', 'sent', 'partial', 'received', 'cancelled');

-- Stock movement direction
CREATE TYPE movement_type AS ENUM ('in', 'out', 'transfer_in', 'transfer_out', 'adjustment', 'sold', 'returned');

-- Stock transfer workflow state
CREATE TYPE transfer_status AS ENUM ('draft', 'in_transit', 'partial', 'completed', 'cancelled');

-- Stock adjustment approval workflow state
CREATE TYPE adjustment_status AS ENUM ('pending', 'approved', 'rejected');

-- Alert rule condition type
CREATE TYPE condition_type AS ENUM (
    'low_stock',
    'excess_stock',
    'reorder_point',
    'expiring_soon',
    'demand_forecast',
    'supplier_lead_time',
    'usage_rate'
);

-- Alert severity level
CREATE TYPE alert_severity AS ENUM ('info', 'warning', 'critical');

-- Integration platform type
CREATE TYPE integration_type AS ENUM ('shopify', 'tokopedia', 'lazada', 'woocommerce', 'custom');

-- Integration sync status
CREATE TYPE sync_status AS ENUM ('idle', 'syncing', 'completed', 'failed');

-- Notification channel
CREATE TYPE notification_channel AS ENUM ('in_app', 'email', 'sms', 'webhook');

-- ============================================================
-- COMPOSITE TYPES
-- ============================================================

-- Geographic coordinates for warehouse location
CREATE TYPE coordinates AS (
    latitude    NUMERIC(10, 7),
    longitude   NUMERIC(10, 7),
    address     TEXT,
    city        TEXT,
    state       TEXT,
    postal_code TEXT,
    country     CHAR(2)
);

-- Business hours definition
CREATE TYPE business_hours AS (
    day_of_week     INT,          -- 0=Sunday, 6=Saturday
    open_time       TIME,
    close_time      TIME,
    is_closed       BOOLEAN DEFAULT FALSE
);

COMMENT ON TYPE plan_type          IS 'Organization subscription tiers';
COMMENT ON TYPE subscription_status IS 'Stripe subscription lifecycle states';
COMMENT ON TYPE user_role          IS 'Role-based access control within an org';
COMMENT ON TYPE serial_status      IS 'Individual serial number lifecycle states';
COMMENT ON TYPE po_status          IS 'Purchase order workflow progression';
COMMENT ON TYPE movement_type       IS 'Inventory movement direction types';
COMMENT ON TYPE transfer_status    IS 'Inter-warehouse transfer workflow states';
COMMENT ON TYPE adjustment_status  IS 'Stock adjustment approval workflow states';
COMMENT ON TYPE condition_type     IS 'Alert rule trigger conditions';
COMMENT ON TYPE alert_severity     IS 'Alert urgency levels';
COMMENT ON TYPE integration_type   IS 'Supported e-commerce platform types';
COMMENT ON TYPE sync_status        IS 'Integration sync job states';
COMMENT ON TYPE notification_channel IS 'Alert delivery channels';
COMMENT ON TYPE coordinates        IS 'Geographic location for warehouses';
COMMENT ON TYPE business_hours     IS 'Operating hours per day of week';