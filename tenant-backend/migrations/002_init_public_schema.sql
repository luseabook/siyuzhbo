-- Public schema for shared data

-- Tenants table
CREATE TABLE IF NOT EXISTS public.tenants (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    contact_name VARCHAR(50),
    contact_phone VARCHAR(20),
    email VARCHAR(100),
    logo VARCHAR(500),
    status VARCHAR(20) DEFAULT 'pending',
    secret_key VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Tenant configs table (资源配额和余额)
CREATE TABLE IF NOT EXISTS public.tenant_configs (
    tenant_id VARCHAR(36) PRIMARY KEY,
    traffic_quota DECIMAL(12,2) DEFAULT 0,      -- 流量配额 (GB)
    used_traffic DECIMAL(12,2) DEFAULT 0,       -- 已用流量 (GB)
    prepaid_balance DECIMAL(12,2) DEFAULT 0,    -- 预付余额 (CNY)
    max_rooms INT DEFAULT 10,
    max_products INT DEFAULT 1000,
    max_members INT DEFAULT 100000,
    config JSONB,
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_tenants_status ON public.tenants(status);
CREATE INDEX IF NOT EXISTS idx_tenants_created_at ON public.tenants(created_at);
