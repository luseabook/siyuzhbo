-- Migration: 045_global_mute_ban_tables.sql
-- Description: Create global mute and ban tables for cross-room user management
-- Requirements: 8.1, 8.2, 9.1

-- Global mute records table (in public schema for cross-tenant access)
-- Stores mute records that apply to ALL live rooms for a tenant
CREATE TABLE IF NOT EXISTS public.user_mute_records (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    duration_type VARCHAR(20) NOT NULL, -- '10min', '30min', '1hour', '24hour', 'permanent'
    muted_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP, -- NULL means permanent mute
    reason VARCHAR(500),
    operator_id VARCHAR(36),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(tenant_id, member_id)
);

-- Index for tenant-based queries
CREATE INDEX IF NOT EXISTS idx_user_mute_records_tenant ON public.user_mute_records(tenant_id);

-- Index for expiration checks (for auto-unmute functionality)
CREATE INDEX IF NOT EXISTS idx_user_mute_records_expires ON public.user_mute_records(expires_at);

-- Global ban records table (in public schema for cross-tenant access)
-- Stores ban records that apply to ALL live rooms for a tenant
CREATE TABLE IF NOT EXISTS public.user_ban_records (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    banned_at TIMESTAMP DEFAULT NOW(),
    reason VARCHAR(500),
    operator_id VARCHAR(36),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(tenant_id, member_id)
);

-- Index for tenant-based queries
CREATE INDEX IF NOT EXISTS idx_user_ban_records_tenant ON public.user_ban_records(tenant_id);

-- Comments:
-- duration_type values:
--   '10min'     - 10 minutes mute
--   '30min'     - 30 minutes mute
--   '1hour'     - 1 hour mute
--   '24hour'    - 24 hours mute
--   'permanent' - permanent mute (expires_at = NULL)
