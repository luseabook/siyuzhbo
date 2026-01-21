-- 财务管理相关表
-- 在租户 schema 中创建

-- 设置 search_path
SET search_path TO tenant_dev_tenant_001, public;

-- 1. 资金流水表
CREATE TABLE IF NOT EXISTS capital_flows (
    id VARCHAR(36) PRIMARY KEY,
    type VARCHAR(20) NOT NULL, -- income/expense
    trading_type VARCHAR(50) NOT NULL, -- order_income/refund_expense/commission_expense/withdraw_expense/recharge_income
    amount DECIMAL(10,2) NOT NULL,
    before_balance DECIMAL(10,2) NOT NULL DEFAULT 0,
    after_balance DECIMAL(10,2) NOT NULL DEFAULT 0,
    order_id VARCHAR(36),
    order_no VARCHAR(50),
    user_id VARCHAR(36),
    user_name VARCHAR(100),
    related_id VARCHAR(36),
    mark TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_capital_flows_type ON capital_flows(type);
CREATE INDEX IF NOT EXISTS idx_capital_flows_trading_type ON capital_flows(trading_type);
CREATE INDEX IF NOT EXISTS idx_capital_flows_created_at ON capital_flows(created_at);
CREATE INDEX IF NOT EXISTS idx_capital_flows_order_id ON capital_flows(order_id);

-- 2. 提现申请表
CREATE TABLE IF NOT EXISTS withdraws (
    id VARCHAR(36) PRIMARY KEY,
    promoter_id VARCHAR(36) NOT NULL,
    promoter_name VARCHAR(100),
    promoter_phone VARCHAR(20),
    promoter_avatar VARCHAR(500),
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending', -- pending/approved/rejected/paid
    remark TEXT,
    reject_reason TEXT,
    payment_proof VARCHAR(500),
    reviewed_by VARCHAR(36),
    reviewed_at TIMESTAMP,
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_withdraws_promoter_id ON withdraws(promoter_id);
CREATE INDEX IF NOT EXISTS idx_withdraws_status ON withdraws(status);
CREATE INDEX IF NOT EXISTS idx_withdraws_created_at ON withdraws(created_at);

-- 3. 更新佣金表结构（如果需要）
-- commissions 表已在之前创建，这里添加缺失的字段
DO $$
BEGIN
    -- 添加 order_no 字段
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_dev_tenant_001' 
                   AND table_name = 'commissions' 
                   AND column_name = 'order_no') THEN
        ALTER TABLE commissions ADD COLUMN order_no VARCHAR(50);
    END IF;
    
    -- 添加 promoter_name 字段
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_dev_tenant_001' 
                   AND table_name = 'commissions' 
                   AND column_name = 'promoter_name') THEN
        ALTER TABLE commissions ADD COLUMN promoter_name VARCHAR(100);
    END IF;
    
    -- 添加 order_amount 字段
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_dev_tenant_001' 
                   AND table_name = 'commissions' 
                   AND column_name = 'order_amount') THEN
        ALTER TABLE commissions ADD COLUMN order_amount DECIMAL(10,2) DEFAULT 0;
    END IF;
    
    -- 添加 commission_rate 字段
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_dev_tenant_001' 
                   AND table_name = 'commissions' 
                   AND column_name = 'commission_rate') THEN
        ALTER TABLE commissions ADD COLUMN commission_rate DECIMAL(5,2) DEFAULT 0;
    END IF;
END $$;

-- 重置 search_path
RESET search_path;

-- 完成
SELECT 'Finance tables created successfully!' as result;
