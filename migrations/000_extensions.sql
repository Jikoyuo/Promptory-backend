-- 000_extensions.sql
-- StockWise: Set up required PostgreSQL extensions
-- This migration MUST run before any table that depends on these extensions.

-- Enable UUID generation with better distribution than gen_random_uuid for indexed UUIDs
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Enable cryptographic functions for API key hashing and password operations
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Enable citext for case-insensitive text (email, slug lookups)
CREATE EXTENSION IF NOT EXISTS "citext";

-- Set UTC as default timezone for the entire database
ALTER DATABASE CURRENT SET timezone TO 'UTC';

-- Standard date formats for JSON:API compatibility
ALTER DATABASE CURRENT SET datestyle TO 'ISO, MDY';
ALTER DATABASE CURRENT SET intervalstyle TO 'iso_8601';

COMMENT ON DATABASE CURRENT IS 'StockWise Inventory Management System - Multi-tenant PostgreSQL database';