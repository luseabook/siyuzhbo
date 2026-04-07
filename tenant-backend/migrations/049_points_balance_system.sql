-- 049_points_balance_system.sql
-- 积分体系 + 余额管理 + 交易设置 + 短信多通道

-- ============================================================
-- 1. 积分设置（单例表，一个租户一套配置）
-- ============================================================
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.points_settings (
    id character varying(36) DEFAULT 'default' NOT NULL PRIMARY KEY,
    name character varying(50) DEFAULT '积分',
    description text DEFAULT '',
    -- 赠送规则
    reward_enabled boolean DEFAULT false,
    reward_ratio numeric(5,2) DEFAULT 0,           -- 消费1元赠送X积分
    reward_trigger character varying(20) DEFAULT 'confirmed', -- confirmed=确认收货后 / paid=支付后
    -- 抵扣规则
    deduct_enabled boolean DEFAULT false,
    deduct_rate numeric(10,4) DEFAULT 0,            -- X积分=1元
    deduct_min_order numeric(10,2) DEFAULT 0,       -- 起用门槛(元)
    deduct_max_ratio numeric(5,2) DEFAULT 0,        -- 最高抵扣比例(%)
    -- 转余额
    convert_to_balance boolean DEFAULT false,
    convert_rate numeric(10,4) DEFAULT 0,           -- X积分=1元余额
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);

ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.points_settings OWNER TO live_user;

-- ============================================================
-- 2. 资产变动流水（积分+余额统一）
-- ============================================================
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.asset_transactions (
    id character varying(36) NOT NULL PRIMARY KEY,
    user_id character varying(36) NOT NULL,
    asset_type character varying(10) NOT NULL,          -- points / balance
    amount numeric(12,2) NOT NULL,                      -- 正=增加，负=减少
    balance_after numeric(12,2) DEFAULT 0,              -- 变动后余额
    scene character varying(50) NOT NULL,                -- order_reward/order_deduct/admin_adjust/convert/sign_in/recharge/withdraw
    description text DEFAULT '',
    admin_remark text DEFAULT '',
    reference_id character varying(36) DEFAULT '',       -- 关联订单ID等
    created_at timestamp without time zone DEFAULT now()
);

ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.asset_transactions OWNER TO live_user;
CREATE INDEX IF NOT EXISTS idx_asset_tx_user ON TENANT_SCHEMA_PLACEHOLDER.asset_transactions(user_id, asset_type, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_asset_tx_scene ON TENANT_SCHEMA_PLACEHOLDER.asset_transactions(scene, created_at DESC);

-- ============================================================
-- 3. 余额设置（单例表）
-- ============================================================
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.balance_settings (
    id character varying(36) DEFAULT 'default' NOT NULL PRIMARY KEY,
    recharge_enabled boolean DEFAULT false,
    withdraw_enabled boolean DEFAULT false,
    withdraw_min numeric(10,2) DEFAULT 10,
    withdraw_max numeric(10,2) DEFAULT 5000,
    withdraw_fee_rate numeric(5,2) DEFAULT 0,       -- 提现手续费率(%)
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);

ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.balance_settings OWNER TO live_user;

-- ============================================================
-- 4. 充值套餐
-- ============================================================
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.recharge_packages (
    id character varying(36) NOT NULL PRIMARY KEY,
    name character varying(50) NOT NULL,
    amount numeric(10,2) NOT NULL,
    gift_amount numeric(10,2) DEFAULT 0,
    sort integer DEFAULT 0,
    is_enabled boolean DEFAULT true,
    created_at timestamp without time zone DEFAULT now()
);

ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.recharge_packages OWNER TO live_user;

-- ============================================================
-- 5. 交易设置（单例表）
-- ============================================================
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.trade_settings (
    id character varying(36) DEFAULT 'default' NOT NULL PRIMARY KEY,
    unpaid_cancel_minutes integer DEFAULT 30,           -- 未支付自动关闭(分钟)
    auto_receive_days integer DEFAULT 15,               -- 自动确认收货(天)
    auto_complete_days integer DEFAULT 7,               -- 确认后自动完成(天)
    after_sale_days integer DEFAULT 7,                  -- 售后申请期(天)
    freight_overlay boolean DEFAULT false,              -- 运费叠加
    invoice_enabled boolean DEFAULT false,              -- 是否开启发票
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);

ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.trade_settings OWNER TO live_user;

-- ============================================================
-- 6. 短信配置（多通道）
-- ============================================================
CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.sms_configs (
    id character varying(36) NOT NULL PRIMARY KEY,
    provider character varying(20) NOT NULL,            -- aliyun/tencent/huawei
    access_key character varying(200) DEFAULT '',
    secret_key character varying(200) DEFAULT '',
    sign_name character varying(50) DEFAULT '',
    region character varying(50) DEFAULT '',             -- 区域（腾讯云/华为云需要）
    sdk_app_id character varying(50) DEFAULT '',         -- 腾讯云SDK AppID
    is_enabled boolean DEFAULT false,
    is_primary boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);

ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.sms_configs OWNER TO live_user;

-- ============================================================
-- 7. 给 members 表添加积分和余额字段（如不存在）
-- ============================================================
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'TENANT_SCHEMA_PLACEHOLDER' AND table_name = 'members' AND column_name = 'points') THEN
        ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.members ADD COLUMN points numeric(12,2) DEFAULT 0;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'TENANT_SCHEMA_PLACEHOLDER' AND table_name = 'members' AND column_name = 'total_points') THEN
        ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.members ADD COLUMN total_points numeric(12,2) DEFAULT 0;
    END IF;
END $$;

-- Insert default settings
INSERT INTO TENANT_SCHEMA_PLACEHOLDER.points_settings (id) VALUES ('default') ON CONFLICT (id) DO NOTHING;
INSERT INTO TENANT_SCHEMA_PLACEHOLDER.balance_settings (id) VALUES ('default') ON CONFLICT (id) DO NOTHING;
INSERT INTO TENANT_SCHEMA_PLACEHOLDER.trade_settings (id) VALUES ('default') ON CONFLICT (id) DO NOTHING;
