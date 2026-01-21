-- Drop foreign key constraints first
ALTER TABLE IF EXISTS categories DROP CONSTRAINT IF EXISTS categories_tenant_id_fkey;
ALTER TABLE IF EXISTS orders DROP CONSTRAINT IF EXISTS orders_tenant_id_fkey;
ALTER TABLE IF EXISTS products DROP CONSTRAINT IF EXISTS products_tenant_id_fkey;
ALTER TABLE IF EXISTS rooms DROP CONSTRAINT IF EXISTS rooms_tenant_id_fkey;
ALTER TABLE IF EXISTS tenant_users DROP CONSTRAINT IF EXISTS tenant_users_tenant_id_fkey;
ALTER TABLE IF EXISTS traffic_quotas DROP CONSTRAINT IF EXISTS traffic_quotas_tenant_id_fkey;
ALTER TABLE IF EXISTS traffic_records DROP CONSTRAINT IF EXISTS traffic_records_tenant_id_fkey;

-- Backup existing data
CREATE TABLE IF NOT EXISTS public.tenants_backup AS SELECT * FROM public.tenants;

-- Drop old table
DROP TABLE IF EXISTS public.tenants CASCADE;

-- Create new table with correct structure
CREATE TABLE public.tenants (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    contact_name VARCHAR(50),
    contact_phone VARCHAR(20),
    email VARCHAR(100),
    logo VARCHAR(500),
    status VARCHAR(20) DEFAULT 'pending',
    secret_key VARCHAR(100) NOT NULL,
    prepaid_balance DECIMAL(12,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_tenants_status ON public.tenants(status);
CREATE INDEX IF NOT EXISTS idx_tenants_created_at ON public.tenants(created_at);

-- Create tenant_configs table
CREATE TABLE IF NOT EXISTS public.tenant_configs (
    tenant_id VARCHAR(36) PRIMARY KEY,
    traffic_quota DECIMAL(12,2) DEFAULT 0,
    used_traffic DECIMAL(12,2) DEFAULT 0,
    max_rooms INT DEFAULT 10,
    max_products INT DEFAULT 1000,
    max_members INT DEFAULT 100000,
    config JSONB,
    prepaid_balance DECIMAL(12,2) DEFAULT 0,
    updated_at TIMESTAMP DEFAULT NOW()
);
