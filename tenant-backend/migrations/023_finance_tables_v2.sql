-- Finance tables migration for tenant schema
-- This script should be run for each tenant schema

-- Create capital_flows table
CREATE TABLE IF NOT EXISTS capital_flows (
    id VARCHAR(36) PRIMARY KEY,
    type VARCHAR(20) NOT NULL,  -- 'income' or 'expense'
    trading_type VARCHAR(50) NOT NULL,  -- 'order_income', 'refund_expense', 'commission_expense', 'withdraw_expense'
    amount DECIMAL(12, 2) NOT NULL DEFAULT 0,
    before_balance DECIMAL(12, 2) NOT NULL DEFAULT 0,
    after_balance DECIMAL(12, 2) NOT NULL DEFAULT 0,
    order_id VARCHAR(36),
    order_no VARCHAR(50),
    user_id VARCHAR(36),
    user_name VARCHAR(100),
    related_id VARCHAR(36),  -- Related record ID (withdraw_id, commission_id, etc.)
    mark TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_capital_flows_type ON capital_flows(type);
CREATE INDEX IF NOT EXISTS idx_capital_flows_trading_type ON capital_flows(trading_type);
CREATE INDEX IF NOT EXISTS idx_capital_flows_created_at ON capital_flows(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_capital_flows_order_no ON capital_flows(order_no);

-- Add missing columns to commissions table
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS order_no VARCHAR(50);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS promoter_name VARCHAR(100);
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS level INTEGER DEFAULT 1;
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS order_amount DECIMAL(12, 2) DEFAULT 0;
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS commission_rate DECIMAL(5, 4) DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_commissions_order_no ON commissions(order_no);
CREATE INDEX IF NOT EXISTS idx_commissions_promoter_id ON commissions(promoter_id);
CREATE INDEX IF NOT EXISTS idx_commissions_status ON commissions(status);
CREATE INDEX IF NOT EXISTS idx_commissions_created_at ON commissions(created_at DESC);

-- Add missing columns to finance_withdraws table (for withdraws API)
ALTER TABLE finance_withdraws ADD COLUMN IF NOT EXISTS promoter_name VARCHAR(100);
ALTER TABLE finance_withdraws ADD COLUMN IF NOT EXISTS promoter_phone VARCHAR(20);
ALTER TABLE finance_withdraws ADD COLUMN IF NOT EXISTS promoter_avatar VARCHAR(500);

-- Create withdraws table as alias/view if needed (the service uses 'withdraws' table name)
-- First check if withdraws table exists, if not create it
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'withdraws' AND table_schema = current_schema()) THEN
        CREATE TABLE withdraws (
            id VARCHAR(36) PRIMARY KEY,
            promoter_id VARCHAR(36) NOT NULL,
            promoter_name VARCHAR(100),
            promoter_phone VARCHAR(20),
            promoter_avatar VARCHAR(500),
            amount DECIMAL(12, 2) NOT NULL DEFAULT 0,
            status VARCHAR(20) NOT NULL DEFAULT 'pending',
            remark TEXT,
            reject_reason TEXT,
            payment_proof TEXT,
            reviewed_by VARCHAR(36),
            reviewed_at TIMESTAMP,
            paid_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        );
        
        CREATE INDEX idx_withdraws_promoter_id ON withdraws(promoter_id);
        CREATE INDEX idx_withdraws_status ON withdraws(status);
        CREATE INDEX idx_withdraws_created_at ON withdraws(created_at DESC);
    END IF;
END $$;
