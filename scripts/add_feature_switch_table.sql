-- 功能开关配置表
-- 在每个租户 schema 下创建

CREATE TABLE IF NOT EXISTS feature_switch_configs (
    id VARCHAR(50) PRIMARY KEY DEFAULT 'default',
    config JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 插入默认配置
INSERT INTO feature_switch_configs (id, config) VALUES ('default', '{
    "review_mode": false,
    "enable_live": true,
    "enable_distribution": true,
    "enable_coupon": true,
    "enable_red_packet": true,
    "enable_seckill": false,
    "enable_combination": false,
    "enable_bargain": false,
    "enable_integral": true,
    "enable_lottery": false,
    "enable_promotion": false,
    "enable_newcomer": false,
    "enable_customer_service": true,
    "enable_feedback": true
}') ON CONFLICT (id) DO NOTHING;
