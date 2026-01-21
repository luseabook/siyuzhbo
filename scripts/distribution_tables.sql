-- 分销系统完整数据库表
-- 参考 CRMEB PRO 分销模块重构
-- 执行方式: 在租户 schema 下执行

-- 系统配置表
CREATE TABLE IF NOT EXISTS system_configs (
    key VARCHAR(100) PRIMARY KEY,
    value TEXT NOT NULL,
    description VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 分销员等级表
CREATE TABLE IF NOT EXISTS agent_levels (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(50) NOT NULL,                    -- 等级名称
    grade INT NOT NULL DEFAULT 0,                 -- 等级值，越大等级越高
    icon VARCHAR(255),                            -- 等级图标
    image VARCHAR(255),                           -- 背景图
    one_brokerage DECIMAL(5,2) DEFAULT 0,         -- 一级佣金上浮比例(%)
    two_brokerage DECIMAL(5,2) DEFAULT 0,         -- 二级佣金上浮比例(%)
    status INT DEFAULT 1,                         -- 状态 0禁用 1启用
    is_del INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 分销员等级任务表
CREATE TABLE IF NOT EXISTS agent_level_tasks (
    id VARCHAR(36) PRIMARY KEY,
    level_id VARCHAR(36) NOT NULL,                -- 关联等级ID
    name VARCHAR(100) NOT NULL,                   -- 任务名称
    type VARCHAR(50) NOT NULL,                    -- 任务类型: spread_count(推广人数), order_count(订单数), order_amount(订单金额), brokerage_amount(佣金金额)
    number DECIMAL(12,2) NOT NULL DEFAULT 0,      -- 任务目标值
    description VARCHAR(255),                     -- 任务描述
    status INT DEFAULT 1,
    is_del INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 分销员等级任务完成记录
CREATE TABLE IF NOT EXISTS agent_level_task_records (
    id VARCHAR(36) PRIMARY KEY,
    uid VARCHAR(36) NOT NULL,                     -- 用户ID
    level_id VARCHAR(36) NOT NULL,                -- 等级ID
    task_id VARCHAR(36) NOT NULL,                 -- 任务ID
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(uid, task_id)
);

-- 用户表扩展字段（如果members表已存在，添加这些字段）
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_uid VARCHAR(36);           -- 推广人ID
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_time TIMESTAMP;            -- 绑定推广人时间
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS is_promoter INT DEFAULT 0;        -- 是否是推广员 0否 1是
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS promoter_time TIMESTAMP;          -- 成为推广员时间
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS agent_level VARCHAR(36);          -- 分销员等级ID
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS brokerage_price DECIMAL(12,2) DEFAULT 0;  -- 可用佣金
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS division_type INT DEFAULT 0;      -- 代理类型 0普通 1区域代理 2代理商 3员工
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS division_id VARCHAR(36);          -- 区域代理ID
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS agent_id VARCHAR(36);             -- 代理商ID
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS staff_id VARCHAR(36);             -- 员工ID
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS division_percent DECIMAL(5,2) DEFAULT 0;  -- 代理佣金比例
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS division_end_time TIMESTAMP;      -- 代理到期时间
-- ALTER TABLE members ADD COLUMN IF NOT EXISTS division_status INT DEFAULT 0;    -- 代理状态

-- 佣金记录表
CREATE TABLE IF NOT EXISTS user_brokerages (
    id VARCHAR(36) PRIMARY KEY,
    uid VARCHAR(36) NOT NULL,                     -- 用户ID
    link_id VARCHAR(36),                          -- 关联ID（订单ID等）
    order_uid VARCHAR(36),                        -- 下单用户ID
    order_price DECIMAL(12,2) DEFAULT 0,          -- 订单金额
    type VARCHAR(50) NOT NULL,                    -- 类型: self_brokerage, one_brokerage, two_brokerage, staff_brokerage, agent_brokerage, division_brokerage, extract, refund
    title VARCHAR(100),                           -- 标题
    number DECIMAL(12,2) NOT NULL DEFAULT 0,      -- 金额
    balance DECIMAL(12,2) DEFAULT 0,              -- 变动后余额
    mark TEXT,                                    -- 备注
    status INT DEFAULT 1,                         -- 状态 0无效 1有效
    frozen_time INT DEFAULT 0,                    -- 冻结时间（秒）
    pm INT DEFAULT 1,                             -- 1收入 0支出
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_brokerages_uid ON user_brokerages(uid);
CREATE INDEX IF NOT EXISTS idx_user_brokerages_link_id ON user_brokerages(link_id);
CREATE INDEX IF NOT EXISTS idx_user_brokerages_type ON user_brokerages(type);
CREATE INDEX IF NOT EXISTS idx_user_brokerages_pm ON user_brokerages(pm);

-- 提现记录表
CREATE TABLE IF NOT EXISTS user_extracts (
    id VARCHAR(36) PRIMARY KEY,
    uid VARCHAR(36) NOT NULL,                     -- 用户ID
    real_name VARCHAR(50),                        -- 真实姓名
    extract_type VARCHAR(20) NOT NULL,            -- 提现方式: bank(银行卡), alipay(支付宝), weixin(微信)
    bank_code VARCHAR(50),                        -- 银行卡号
    bank_name VARCHAR(100),                       -- 银行名称
    bank_address VARCHAR(255),                    -- 开户行地址
    alipay_code VARCHAR(100),                     -- 支付宝账号
    extract_price DECIMAL(12,2) NOT NULL,         -- 提现金额
    balance DECIMAL(12,2) DEFAULT 0,              -- 提现后余额
    mark TEXT,                                    -- 备注
    status INT DEFAULT 0,                         -- 状态 -1未通过 0审核中 1已提现
    fail_msg VARCHAR(255),                        -- 失败原因
    fail_time TIMESTAMP,                          -- 失败时间
    wechat VARCHAR(100),                          -- 微信号
    qrcode_url VARCHAR(255),                      -- 收款码
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_extracts_uid ON user_extracts(uid);
CREATE INDEX IF NOT EXISTS idx_user_extracts_status ON user_extracts(status);

-- 订单表扩展字段（如果orders表已存在，添加这些字段）
-- ALTER TABLE orders ADD COLUMN IF NOT EXISTS spread_uid VARCHAR(36);            -- 一级推广人ID
-- ALTER TABLE orders ADD COLUMN IF NOT EXISTS spread_two_uid VARCHAR(36);        -- 二级推广人ID
-- ALTER TABLE orders ADD COLUMN IF NOT EXISTS one_brokerage DECIMAL(12,2) DEFAULT 0;     -- 一级佣金
-- ALTER TABLE orders ADD COLUMN IF NOT EXISTS two_brokerage DECIMAL(12,2) DEFAULT 0;     -- 二级佣金
-- ALTER TABLE orders ADD COLUMN IF NOT EXISTS division_id VARCHAR(36);           -- 区域代理ID
-- ALTER TABLE orders ADD COLUMN IF NOT EXISTS division_brokerage DECIMAL(12,2) DEFAULT 0; -- 区域代理佣金
-- ALTER TABLE orders ADD COLUMN IF NOT EXISTS agent_id VARCHAR(36);              -- 代理商ID
-- ALTER TABLE orders ADD COLUMN IF NOT EXISTS agent_brokerage DECIMAL(12,2) DEFAULT 0;   -- 代理商佣金
-- ALTER TABLE orders ADD COLUMN IF NOT EXISTS staff_id VARCHAR(36);              -- 员工ID
-- ALTER TABLE orders ADD COLUMN IF NOT EXISTS staff_brokerage DECIMAL(12,2) DEFAULT 0;   -- 员工佣金

-- 插入默认分销配置
INSERT INTO system_configs (key, value, description) VALUES
    ('brokerage_func_status', '1', '分销功能开关 0关闭 1开启'),
    ('store_brokerage_ratio', '10', '一级分销佣金比例(%)'),
    ('store_brokerage_two', '5', '二级分销佣金比例(%)'),
    ('brokerage_level', '2', '分销层级 1一级 2二级'),
    ('is_self_brokerage', '0', '自购返佣 0关闭 1开启'),
    ('store_brokerage_binding_status', '1', '绑定类型 1永久 2时间段 3下单绑定'),
    ('store_brokerage_binding_time', '30', '绑定时间(天)'),
    ('brokerage_user_status', '0', '推广用户返佣 0关闭 1开启'),
    ('brokerage_user_price', '0', '推广用户返佣金额'),
    ('extract_min_price', '10', '最低提现金额'),
    ('extract_max_price', '10000', '最高提现金额'),
    ('brokerage_frozen_time', '7', '佣金冻结时间(天)'),
    ('division_status', '0', '代理商功能 0关闭 1开启')
ON CONFLICT (key) DO NOTHING;

-- 插入默认分销员等级
INSERT INTO agent_levels (id, name, grade, one_brokerage, two_brokerage, status) VALUES
    ('level_default', '普通分销员', 0, 0, 0, 1),
    ('level_silver', '银牌分销员', 1, 5, 5, 1),
    ('level_gold', '金牌分销员', 2, 10, 10, 1),
    ('level_diamond', '钻石分销员', 3, 15, 15, 1)
ON CONFLICT (id) DO NOTHING;
