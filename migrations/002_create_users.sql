-- 002_create_users.sql
-- StockWise: User accounts scoped to an organization
-- Users belong to one org and have role-based permissions within it.

CREATE TABLE users (
    id                    UUID          PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id       UUID          NOT NULL REFERENCES organizations(id),

    -- Identity
    email                 CITEXT        NOT NULL,
    password_hash         VARCHAR(255)  NOT NULL,
    full_name             VARCHAR(255)  NOT NULL,
    phone                 VARCHAR(50),

    -- Role and permissions
    role                  user_role    NOT NULL DEFAULT 'viewer'::user_role,
    permissions           user_permission[] NOT NULL DEFAULT '{}',
    is_active             BOOLEAN       NOT NULL DEFAULT TRUE,

    -- MFA / security
    mfa_enabled           BOOLEAN       NOT NULL DEFAULT FALSE,
    mfa_secret            VARCHAR(255),
    mfa_recovery_codes    TEXT[],

    -- Password policy
    password_changed_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    failed_login_attempts INT           NOT NULL DEFAULT 0,
    locked_until          TIMESTAMPTZ,

    -- OAuth / SSO
    auth_provider         VARCHAR(50)   DEFAULT 'email',
    auth_provider_id      VARCHAR(255),

    -- Avatar
    avatar_url            VARCHAR(500),

    -- Soft delete
    deleted_at            TIMESTAMPTZ,

    -- Ownership tracking
    created_by            UUID,

    created_at            TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

    -- Ensure email uniqueness within an org (composite unique, not global)
    CONSTRAINT users_org_email_unique UNIQUE (organization_id, email)
);

-- Per-org email uniqueness index (supports upsert / invite logic)
CREATE INDEX idx_users_org_email ON users(organization_id, email);

-- Index for auth lookups (login endpoint)
CREATE INDEX idx_users_email ON users(email);

-- Index for org member listing
CREATE INDEX idx_users_organization_id ON users(organization_id);

-- Index for org admins (permissions checks, notifications)
CREATE INDEX idx_users_role ON users(organization_id, role) WHERE is_active = TRUE;

-- Index for soft-delete cleanup jobs
CREATE INDEX idx_users_deleted_at ON users(deleted_at) WHERE deleted_at IS NOT NULL;

COMMENT ON TABLE users IS 'User accounts scoped to an organization with role-based access control.';
COMMENT ON COLUMN users.permissions      IS 'Granular override permissions array (beyond role defaults)';
COMMENT ON COLUMN users.failed_login_attempts IS 'Incremented on bad password; account locked after 5 failures';
COMMENT ON COLUMN users.auth_provider    IS 'email, google, microsoft, saml — determines auth method';
COMMENT ON COLUMN users.mfa_recovery_codes IS 'One-time recovery codes stored as bcrypt hashes';