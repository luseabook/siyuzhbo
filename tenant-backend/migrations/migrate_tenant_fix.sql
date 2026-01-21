-- 补充修复迁移脚本
-- 修复剩余的缺失列和类型问题

SET search_path TO tenant_69947e17bf10cf53de12a6082a1fe610, public;

-- 1. red_packets 表补充列
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS total_num INT DEFAULT 0;
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS receive_num INT DEFAULT 0;
ALTER TABLE red_packets ADD COLUMN IF NOT EXISTS receive_amount DECIMAL(10,2) DEFAULT 0;

-- 2. coupons 表补充列
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS use_start_time TIMESTAMP;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS use_end_time TIMESTAMP;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS coupon_type VARCHAR(20) DEFAULT 'general';
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS sort INT DEFAULT 0;

-- 3. members 表修复 agent_level 类型 (从INT改为VARCHAR)
-- 先检查列是否存在，如果存在且类型不对则修改
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
        AND table_name = 'members' 
        AND column_name = 'agent_level'
        AND data_type != 'character varying'
    ) THEN
        ALTER TABLE members DROP COLUMN agent_level;
        ALTER TABLE members ADD COLUMN agent_level VARCHAR(36);
    ELSIF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
        AND table_name = 'members' 
        AND column_name = 'agent_level'
    ) THEN
        ALTER TABLE members ADD COLUMN agent_level VARCHAR(36);
    END IF;
END $$;

-- 4. extracts 表补充列
ALTER TABLE extracts ADD COLUMN IF NOT EXISTS balance DECIMAL(10,2) DEFAULT 0;

-- 5. members 表补充分销相关列
ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_uid VARCHAR(36);
ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_time TIMESTAMP;
ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_count INT DEFAULT 0;
ALTER TABLE members ADD COLUMN IF NOT EXISTS brokerage_price DECIMAL(10,2) DEFAULT 0;

-- 6. 创建 withdraws 表（如果不存在）
CREATE TABLE IF NOT EXISTS withdraws (
    id VARCHAR(36) PRIMARY KEY,
    promoter_id VARCHAR(36) NOT NULL,
    promoter_name VARCHAR(100),
    promoter_phone VARCHAR(20),
    promoter_avatar VARCHAR(500),
    amount DECIMAL(10,2) NOT NULL,
    balance DECIMAL(10,2) DEFAULT 0,
    status VARCHAR(20) DEFAULT 'pending',
    remark TEXT,
    reject_reason TEXT,
    payment_proof VARCHAR(500),
    reviewed_by VARCHAR(36),
    reviewed_at TIMESTAMP,
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 7. 创建 user_coupons 表（用户领取的优惠券）
CREATE TABLE IF NOT EXISTS user_coupons (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    coupon_id VARCHAR(36) NOT NULL,
    status VARCHAR(20) DEFAULT 'unused',
    used_at TIMESTAMP,
    order_id VARCHAR(36),
    expire_time TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 8. 创建 user_red_packets 表（用户领取的红包）
CREATE TABLE IF NOT EXISTS user_red_packets (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    red_packet_id VARCHAR(36) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'received',
    created_at TIMESTAMP DEFAULT NOW()
);

-- 9. products 表补充列
ALTER TABLE products ADD COLUMN IF NOT EXISTS commission_rate DECIMAL(5,2) DEFAULT 0;
ALTER TABLE products ADD COLUMN IF NOT EXISTS is_commission BOOLEAN DEFAULT FALSE;

-- 10. orders 表补充列
ALTER TABLE orders ADD COLUMN IF NOT EXISTS commission_amount DECIMAL(10,2) DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS is_commission BOOLEAN DEFAULT FALSE;

RESET search_path;

SELECT '补充修复完成!' as result;
