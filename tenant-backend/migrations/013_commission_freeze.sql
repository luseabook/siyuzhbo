-- 佣金冻结期机制
-- 佣金状态：pending(待结算) -> frozen(冻结中) -> settled(可提现) -> withdrawn(已提现)
-- 冻结期默认7天，防止退款后佣金已被提走

SET search_path TO tenant_dev_tenant_001;

-- 修改佣金表，添加冻结相关字段
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS freeze_until TIMESTAMP;
ALTER TABLE commissions ADD COLUMN IF NOT EXISTS frozen_at TIMESTAMP;

-- 更新status字段注释（状态流转：pending -> frozen -> settled -> withdrawn）
COMMENT ON COLUMN commissions.status IS '状态: pending(待结算), frozen(冻结中), settled(可提现), withdrawn(已提现), rollback(已回滚)';
COMMENT ON COLUMN commissions.freeze_until IS '冻结截止时间，过了这个时间自动变为settled';
COMMENT ON COLUMN commissions.frozen_at IS '进入冻结状态的时间';

-- 佣金配置表
CREATE TABLE IF NOT EXISTS commission_configs (
    id VARCHAR(36) PRIMARY KEY,
    freeze_days INT NOT NULL DEFAULT 7, -- 冻结天数
    min_withdraw_amount DECIMAL(10,2) NOT NULL DEFAULT 10.00, -- 最低提现金额
    withdraw_fee_rate DECIMAL(5,4) DEFAULT 0, -- 提现手续费比例
    auto_settle_enabled BOOLEAN DEFAULT true, -- 是否自动结算
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 插入默认配置
INSERT INTO commission_configs (id, freeze_days, min_withdraw_amount, withdraw_fee_rate, auto_settle_enabled)
VALUES ('default', 7, 10.00, 0, true)
ON CONFLICT (id) DO NOTHING;

-- 佣金回滚记录表（退款时回滚佣金）
CREATE TABLE IF NOT EXISTS commission_rollbacks (
    id VARCHAR(36) PRIMARY KEY,
    commission_id VARCHAR(36) NOT NULL REFERENCES commissions(id),
    order_id VARCHAR(36) NOT NULL,
    refund_id VARCHAR(36), -- 关联退款单
    rollback_amount DECIMAL(10,2) NOT NULL,
    reason TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_commission_rollbacks_commission_id ON commission_rollbacks(commission_id);
CREATE INDEX idx_commission_rollbacks_order_id ON commission_rollbacks(order_id);

RESET search_path;

COMMENT ON TABLE tenant_dev_tenant_001.commission_configs IS '佣金配置表';
COMMENT ON TABLE tenant_dev_tenant_001.commission_rollbacks IS '佣金回滚记录表';
