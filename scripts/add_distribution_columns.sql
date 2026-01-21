-- 分销系统扩展字段
-- 为 members 和 orders 表添加分销相关字段
-- 在租户 schema 下执行

-- Members 表扩展字段
ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_uid VARCHAR(36);           -- 推广人ID
ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_time TIMESTAMP;            -- 绑定推广人时间
ALTER TABLE members ADD COLUMN IF NOT EXISTS is_promoter INT DEFAULT 0;        -- 是否是推广员 0否 1是
ALTER TABLE members ADD COLUMN IF NOT EXISTS promoter_time TIMESTAMP;          -- 成为推广员时间
ALTER TABLE members ADD COLUMN IF NOT EXISTS agent_level VARCHAR(36);          -- 分销员等级ID
ALTER TABLE members ADD COLUMN IF NOT EXISTS brokerage_price DECIMAL(12,2) DEFAULT 0;  -- 可用佣金
ALTER TABLE members ADD COLUMN IF NOT EXISTS division_type INT DEFAULT 0;      -- 代理类型 0普通 1区域代理 2代理商 3员工
ALTER TABLE members ADD COLUMN IF NOT EXISTS division_id VARCHAR(36);          -- 区域代理ID
ALTER TABLE members ADD COLUMN IF NOT EXISTS agent_id VARCHAR(36);             -- 代理商ID
ALTER TABLE members ADD COLUMN IF NOT EXISTS staff_id VARCHAR(36);             -- 员工ID
ALTER TABLE members ADD COLUMN IF NOT EXISTS division_percent DECIMAL(5,2) DEFAULT 0;  -- 代理佣金比例
ALTER TABLE members ADD COLUMN IF NOT EXISTS division_end_time TIMESTAMP;      -- 代理到期时间
ALTER TABLE members ADD COLUMN IF NOT EXISTS division_status INT DEFAULT 0;    -- 代理状态

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_members_spread_uid ON members(spread_uid);
CREATE INDEX IF NOT EXISTS idx_members_is_promoter ON members(is_promoter);
CREATE INDEX IF NOT EXISTS idx_members_agent_level ON members(agent_level);

-- Orders 表扩展字段
ALTER TABLE orders ADD COLUMN IF NOT EXISTS spread_uid VARCHAR(36);            -- 一级推广人ID
ALTER TABLE orders ADD COLUMN IF NOT EXISTS spread_two_uid VARCHAR(36);        -- 二级推广人ID
ALTER TABLE orders ADD COLUMN IF NOT EXISTS one_brokerage DECIMAL(12,2) DEFAULT 0;     -- 一级佣金
ALTER TABLE orders ADD COLUMN IF NOT EXISTS two_brokerage DECIMAL(12,2) DEFAULT 0;     -- 二级佣金
ALTER TABLE orders ADD COLUMN IF NOT EXISTS division_id VARCHAR(36);           -- 区域代理ID
ALTER TABLE orders ADD COLUMN IF NOT EXISTS division_brokerage DECIMAL(12,2) DEFAULT 0; -- 区域代理佣金
ALTER TABLE orders ADD COLUMN IF NOT EXISTS agent_id VARCHAR(36);              -- 代理商ID
ALTER TABLE orders ADD COLUMN IF NOT EXISTS agent_brokerage DECIMAL(12,2) DEFAULT 0;   -- 代理商佣金
ALTER TABLE orders ADD COLUMN IF NOT EXISTS staff_id VARCHAR(36);              -- 员工ID
ALTER TABLE orders ADD COLUMN IF NOT EXISTS staff_brokerage DECIMAL(12,2) DEFAULT 0;   -- 员工佣金

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_orders_spread_uid ON orders(spread_uid);
CREATE INDEX IF NOT EXISTS idx_orders_spread_two_uid ON orders(spread_two_uid);
