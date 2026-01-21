-- Traffic and Prepaid Balance Management Tables

-- Traffic purchase logs table
CREATE TABLE IF NOT EXISTS admin.traffic_purchase_logs (
    id VARCHAR(36) PRIMARY KEY,
    amount DECIMAL(12,2) NOT NULL,
    note TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Traffic adjustment logs table
CREATE TABLE IF NOT EXISTS admin.traffic_adjustment_logs (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    delta DECIMAL(12,2) NOT NULL,
    reason TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Prepaid recharge logs table
CREATE TABLE IF NOT EXISTS admin.prepaid_recharge_logs (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    amount DECIMAL(12,2) NOT NULL,
    note TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Add prepaid_balance column to tenant_configs if not exists
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_schema = 'public' 
        AND table_name = 'tenant_configs' 
        AND column_name = 'prepaid_balance'
    ) THEN
        ALTER TABLE public.tenant_configs ADD COLUMN prepaid_balance DECIMAL(12,2) DEFAULT 0;
    END IF;
END $$;

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_traffic_allocations_tenant_id ON admin.traffic_allocations(tenant_id);
CREATE INDEX IF NOT EXISTS idx_traffic_consumptions_tenant_id ON admin.traffic_consumptions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_traffic_consumptions_created_at ON admin.traffic_consumptions(created_at);
CREATE INDEX IF NOT EXISTS idx_traffic_purchase_logs_created_at ON admin.traffic_purchase_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_traffic_adjustment_logs_tenant_id ON admin.traffic_adjustment_logs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_prepaid_recharge_logs_tenant_id ON admin.prepaid_recharge_logs(tenant_id);
