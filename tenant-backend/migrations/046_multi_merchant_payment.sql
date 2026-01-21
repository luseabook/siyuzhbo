-- Migration: 046_multi_merchant_payment.sql
-- Description: 多商户收款服务数据库表
-- Requirements: 9.1, 9.4 - 数据持久化与安全存储

-- ============================================
-- 1. wechat_merchant_accounts 微信商户号账户表
-- ============================================
CREATE TABLE IF NOT EXISTS wechat_merchant_accounts (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    name VARCHAR(100) NOT NULL,                          -- 商户号名称（便于识别）
    app_id VARCHAR(100) NOT NULL,                        -- 微信AppID
    mch_id VARCHAR(50) NOT NULL,                         -- 商户号
    api_key TEXT NOT NULL,                               -- API密钥（AES-256加密存储）
    api_key_v3 TEXT,                                     -- API V3密钥（AES-256加密存储）
    serial_no VARCHAR(100),                              -- 证书序列号
    private_key TEXT,                                    -- 私钥（AES-256加密存储）
    certificate TEXT,                                    -- 证书（AES-256加密存储）
    notify_url VARCHAR(500),                             -- 回调地址
    weight INT DEFAULT 1,                                -- 权重（用于加权随机）
    enabled BOOLEAN DEFAULT true,                        -- 是否启用
    is_deleted BOOLEAN DEFAULT false,                    -- 软删除标记
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- 唯一约束：同一商户号只能有一个未删除的记录
CREATE UNIQUE INDEX IF NOT EXISTS idx_merchant_accounts_mch_id_unique 
    ON wechat_merchant_accounts(mch_id) WHERE is_deleted = false;

-- 索引：查询启用的商户号
CREATE INDEX IF NOT EXISTS idx_merchant_accounts_enabled 
    ON wechat_merchant_accounts(enabled) WHERE is_deleted = false;

-- 索引：按商户号查询
CREATE INDEX IF NOT EXISTS idx_merchant_accounts_mch_id 
    ON wechat_merchant_accounts(mch_id);

-- 表注释
COMMENT ON TABLE wechat_merchant_accounts IS '微信支付商户号账户表';
COMMENT ON COLUMN wechat_merchant_accounts.api_key IS 'API密钥（AES-256加密存储）';
COMMENT ON COLUMN wechat_merchant_accounts.api_key_v3 IS 'API V3密钥（AES-256加密存储）';
COMMENT ON COLUMN wechat_merchant_accounts.private_key IS '商户私钥（AES-256加密存储）';
COMMENT ON COLUMN wechat_merchant_accounts.certificate IS '商户证书（AES-256加密存储）';
COMMENT ON COLUMN wechat_merchant_accounts.weight IS '权重值，用于加权随机选择策略';


-- ============================================
-- 2. payment_router_config 支付路由配置表
-- ============================================
CREATE TABLE IF NOT EXISTS payment_router_config (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    
    -- 商户号选择策略
    selection_strategy VARCHAR(20) DEFAULT 'random',     -- random, weighted, round_robin, smart
    
    -- 随机金额配置
    random_amount_enabled BOOLEAN DEFAULT false,
    random_amount_min INT DEFAULT 1,                     -- 最小随机分（1-99）
    random_amount_max INT DEFAULT 50,                    -- 最大随机分（1-99）
    random_amount_mode VARCHAR(10) DEFAULT 'reduce',     -- reduce(立减), add(加价), both(双向)
    
    -- 自动禁用配置
    auto_disable_enabled BOOLEAN DEFAULT false,
    auto_disable_threshold DECIMAL(5,2) DEFAULT 0.80,    -- 成功率阈值
    
    -- 频率控制配置
    cooldown_enabled BOOLEAN DEFAULT false,
    cooldown_seconds INT DEFAULT 60,                     -- 同一用户支付冷却时间
    daily_limit_per_user INT DEFAULT 10,                 -- 单用户每日支付次数限制
    
    -- 新号养护配置
    new_merchant_protection BOOLEAN DEFAULT true,
    new_merchant_days INT DEFAULT 7,                     -- 养护期天数
    new_merchant_max_amount DECIMAL(12,2) DEFAULT 500.00,    -- 养护期单笔限额
    new_merchant_daily_limit DECIMAL(12,2) DEFAULT 5000.00,  -- 养护期日限额
    
    -- 时间控制配置
    night_mode_enabled BOOLEAN DEFAULT false,
    night_mode_start VARCHAR(5) DEFAULT '01:00',         -- 夜间模式开始时间
    night_mode_end VARCHAR(5) DEFAULT '05:00',           -- 夜间模式结束时间
    night_mode_max_amount DECIMAL(12,2) DEFAULT 200.00,  -- 夜间单笔限额
    
    max_retry_count INT DEFAULT 3,                       -- 最大重试次数
    round_robin_index INT DEFAULT 0,                     -- 轮询索引
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 表注释
COMMENT ON TABLE payment_router_config IS '支付路由配置表';
COMMENT ON COLUMN payment_router_config.selection_strategy IS '商户号选择策略: random-随机, weighted-加权随机, round_robin-轮询, smart-智能路由';
COMMENT ON COLUMN payment_router_config.random_amount_mode IS '随机金额模式: reduce-立减, add-加价, both-双向随机';
COMMENT ON COLUMN payment_router_config.auto_disable_threshold IS '自动禁用阈值，成功率低于此值时自动禁用商户号';

-- ============================================
-- 3. merchant_payment_stats 商户支付统计表
-- ============================================
CREATE TABLE IF NOT EXISTS merchant_payment_stats (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    merchant_id VARCHAR(36) NOT NULL REFERENCES wechat_merchant_accounts(id),
    date DATE NOT NULL,                                  -- 统计日期
    total_count INT DEFAULT 0,                           -- 总交易次数
    success_count INT DEFAULT 0,                         -- 成功次数
    failure_count INT DEFAULT 0,                         -- 失败次数
    total_amount DECIMAL(12,2) DEFAULT 0,                -- 总交易金额
    success_amount DECIMAL(12,2) DEFAULT 0,              -- 成功交易金额
    success_rate DECIMAL(5,4) DEFAULT 0,                 -- 成功率
    daily_limit_usage DECIMAL(5,4) DEFAULT 0,            -- 日限额使用率
    last_fail_reason TEXT,                               -- 最后失败原因
    risk_score INT DEFAULT 0,                            -- 风险评分 0-100
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 唯一约束：每个商户号每天只有一条统计记录
CREATE UNIQUE INDEX IF NOT EXISTS idx_merchant_stats_merchant_date 
    ON merchant_payment_stats(merchant_id, date);

-- 索引：按日期查询
CREATE INDEX IF NOT EXISTS idx_merchant_stats_date 
    ON merchant_payment_stats(date);

-- 索引：按风险评分查询
CREATE INDEX IF NOT EXISTS idx_merchant_stats_risk 
    ON merchant_payment_stats(risk_score);

-- 表注释
COMMENT ON TABLE merchant_payment_stats IS '商户支付统计表';
COMMENT ON COLUMN merchant_payment_stats.success_rate IS '成功率，范围0-1';
COMMENT ON COLUMN merchant_payment_stats.daily_limit_usage IS '日限额使用率，范围0-1';
COMMENT ON COLUMN merchant_payment_stats.risk_score IS '风险评分，范围0-100，越高风险越大';


-- ============================================
-- 4. user_payment_behavior 用户支付行为表
-- ============================================
CREATE TABLE IF NOT EXISTS user_payment_behavior (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    user_id VARCHAR(100) NOT NULL,                       -- OpenID 或 会员ID
    date DATE NOT NULL,                                  -- 统计日期
    payment_count INT DEFAULT 0,                         -- 支付次数
    total_amount DECIMAL(12,2) DEFAULT 0,                -- 总支付金额
    last_payment_at TIMESTAMP,                           -- 最后支付时间
    last_client_ip VARCHAR(50),                          -- 最后支付IP
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 唯一约束：每个用户每天只有一条行为记录
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_behavior_user_date 
    ON user_payment_behavior(user_id, date);

-- 索引：按日期查询
CREATE INDEX IF NOT EXISTS idx_user_behavior_date 
    ON user_payment_behavior(date);

-- 索引：按用户查询
CREATE INDEX IF NOT EXISTS idx_user_behavior_user 
    ON user_payment_behavior(user_id);

-- 表注释
COMMENT ON TABLE user_payment_behavior IS '用户支付行为表，用于风控频率控制';
COMMENT ON COLUMN user_payment_behavior.user_id IS '用户标识，可以是OpenID或会员ID';

-- ============================================
-- 5. merchant_audit_logs 商户号审计日志表
-- ============================================
CREATE TABLE IF NOT EXISTS merchant_audit_logs (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    merchant_id VARCHAR(36) NOT NULL,                    -- 商户号ID
    action VARCHAR(50) NOT NULL,                         -- 操作类型: create, update, delete, enable, disable
    operator_id VARCHAR(36),                             -- 操作员ID
    old_value JSONB,                                     -- 变更前的值
    new_value JSONB,                                     -- 变更后的值
    created_at TIMESTAMP DEFAULT NOW()
);

-- 索引：按商户号查询
CREATE INDEX IF NOT EXISTS idx_audit_logs_merchant 
    ON merchant_audit_logs(merchant_id);

-- 索引：按创建时间查询
CREATE INDEX IF NOT EXISTS idx_audit_logs_created 
    ON merchant_audit_logs(created_at);

-- 表注释
COMMENT ON TABLE merchant_audit_logs IS '商户号审计日志表';
COMMENT ON COLUMN merchant_audit_logs.action IS '操作类型: create-创建, update-更新, delete-删除, enable-启用, disable-禁用';

-- ============================================
-- 6. 扩展 payment_logs 表添加新字段
-- ============================================
-- 添加商户号ID字段
ALTER TABLE payment_logs ADD COLUMN IF NOT EXISTS merchant_account_id VARCHAR(36);

-- 添加客户端IP字段
ALTER TABLE payment_logs ADD COLUMN IF NOT EXISTS client_ip VARCHAR(50);

-- 添加风控检查结果字段
ALTER TABLE payment_logs ADD COLUMN IF NOT EXISTS risk_check_result JSONB;

-- 字段注释
COMMENT ON COLUMN payment_logs.merchant_account_id IS '使用的商户号ID';
COMMENT ON COLUMN payment_logs.client_ip IS '客户端IP地址';
COMMENT ON COLUMN payment_logs.risk_check_result IS '风控检查结果JSON';

-- ============================================
-- 7. 添加触发器：自动更新 updated_at
-- ============================================
CREATE OR REPLACE FUNCTION update_multi_merchant_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- wechat_merchant_accounts 表触发器
DROP TRIGGER IF EXISTS trigger_merchant_accounts_updated_at ON wechat_merchant_accounts;
CREATE TRIGGER trigger_merchant_accounts_updated_at
    BEFORE UPDATE ON wechat_merchant_accounts
    FOR EACH ROW
    EXECUTE FUNCTION update_multi_merchant_updated_at();

-- payment_router_config 表触发器
DROP TRIGGER IF EXISTS trigger_router_config_updated_at ON payment_router_config;
CREATE TRIGGER trigger_router_config_updated_at
    BEFORE UPDATE ON payment_router_config
    FOR EACH ROW
    EXECUTE FUNCTION update_multi_merchant_updated_at();

-- merchant_payment_stats 表触发器
DROP TRIGGER IF EXISTS trigger_merchant_stats_updated_at ON merchant_payment_stats;
CREATE TRIGGER trigger_merchant_stats_updated_at
    BEFORE UPDATE ON merchant_payment_stats
    FOR EACH ROW
    EXECUTE FUNCTION update_multi_merchant_updated_at();

-- user_payment_behavior 表触发器
DROP TRIGGER IF EXISTS trigger_user_behavior_updated_at ON user_payment_behavior;
CREATE TRIGGER trigger_user_behavior_updated_at
    BEFORE UPDATE ON user_payment_behavior
    FOR EACH ROW
    EXECUTE FUNCTION update_multi_merchant_updated_at();

-- ============================================
-- 8. 插入默认路由配置
-- ============================================
INSERT INTO payment_router_config (id, selection_strategy, random_amount_enabled, random_amount_min, random_amount_max)
VALUES ('default', 'random', false, 1, 50)
ON CONFLICT (id) DO NOTHING;

SELECT '046_multi_merchant_payment migration completed!' as result;
