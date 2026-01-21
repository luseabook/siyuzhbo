-- ============================================
-- 修复新租户表结构迁移脚本
-- 目标租户: tenant_4a77e4f78bac30fe161dcb2d50936567
-- 参考租户: tenant_69947e17bf10cf53de12a6082a1fe610
-- 生成时间: 2026-01-09
-- ============================================

-- 设置目标 schema
SET search_path TO tenant_4a77e4f78bac30fe161dcb2d50936567;

-- ============================================
-- 1. 修复 members 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- agent_level: 代理等级ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'agent_level') THEN
        ALTER TABLE members ADD COLUMN agent_level VARCHAR(36);
    END IF;

    -- spread_uid: 推广人ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'spread_uid') THEN
        ALTER TABLE members ADD COLUMN spread_uid VARCHAR(36);
    END IF;

    -- is_promoter: 是否为推广员 (0=否, 1=是)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'is_promoter') THEN
        ALTER TABLE members ADD COLUMN is_promoter INTEGER DEFAULT 0;
    END IF;

    -- spread_time: 绑定推广人时间
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'spread_time') THEN
        ALTER TABLE members ADD COLUMN spread_time TIMESTAMP;
    END IF;

    -- spread_count: 推广人数
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'spread_count') THEN
        ALTER TABLE members ADD COLUMN spread_count INTEGER DEFAULT 0;
    END IF;

    -- promoter_time: 成为推广员时间
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'promoter_time') THEN
        ALTER TABLE members ADD COLUMN promoter_time TIMESTAMP;
    END IF;

    -- frozen_brokerage: 冻结佣金
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'frozen_brokerage') THEN
        ALTER TABLE members ADD COLUMN frozen_brokerage NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- withdraw_brokerage: 已提现佣金
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'withdraw_brokerage') THEN
        ALTER TABLE members ADD COLUMN withdraw_brokerage NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- wx_openid: 微信小程序openid
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'wx_openid') THEN
        ALTER TABLE members ADD COLUMN wx_openid VARCHAR(100);
    END IF;

    -- wx_mp_openid: 微信公众号openid
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'wx_mp_openid') THEN
        ALTER TABLE members ADD COLUMN wx_mp_openid VARCHAR(100);
    END IF;

    -- wx_unionid: 微信unionid
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'wx_unionid') THEN
        ALTER TABLE members ADD COLUMN wx_unionid VARCHAR(100);
    END IF;

    -- wx_session_key: 微信session_key
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'wx_session_key') THEN
        ALTER TABLE members ADD COLUMN wx_session_key VARCHAR(200);
    END IF;

    -- register_source: 注册来源
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'register_source') THEN
        ALTER TABLE members ADD COLUMN register_source VARCHAR(50);
    END IF;

    -- deleted_at: 软删除时间
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'deleted_at') THEN
        ALTER TABLE members ADD COLUMN deleted_at TIMESTAMP;
    END IF;

    -- balance: 用户余额
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'balance') THEN
        ALTER TABLE members ADD COLUMN balance NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- invite_code: 邀请码
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'invite_code') THEN
        ALTER TABLE members ADD COLUMN invite_code VARCHAR(20);
    END IF;

    RAISE NOTICE 'members 表字段修复完成';
END $$;

-- ============================================
-- 2. 修复 orders 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- spread_uid: 一级推广人ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'orders' AND column_name = 'spread_uid') THEN
        ALTER TABLE orders ADD COLUMN spread_uid VARCHAR(36);
    END IF;

    -- pay_amount: 实际支付金额
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'orders' AND column_name = 'pay_amount') THEN
        ALTER TABLE orders ADD COLUMN pay_amount NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- spread_two_uid: 二级推广人ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'orders' AND column_name = 'spread_two_uid') THEN
        ALTER TABLE orders ADD COLUMN spread_two_uid VARCHAR(36);
    END IF;

    -- one_brokerage: 一级佣金
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'orders' AND column_name = 'one_brokerage') THEN
        ALTER TABLE orders ADD COLUMN one_brokerage NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- two_brokerage: 二级佣金
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'orders' AND column_name = 'two_brokerage') THEN
        ALTER TABLE orders ADD COLUMN two_brokerage NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- commission_amount: 佣金总额
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'orders' AND column_name = 'commission_amount') THEN
        ALTER TABLE orders ADD COLUMN commission_amount NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- is_commission: 是否已计算佣金
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'orders' AND column_name = 'is_commission') THEN
        ALTER TABLE orders ADD COLUMN is_commission BOOLEAN DEFAULT FALSE;
    END IF;

    -- is_deleted: 是否删除
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'orders' AND column_name = 'is_deleted') THEN
        ALTER TABLE orders ADD COLUMN is_deleted BOOLEAN DEFAULT FALSE;
    END IF;

    -- deleted_at: 删除时间
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'orders' AND column_name = 'deleted_at') THEN
        ALTER TABLE orders ADD COLUMN deleted_at TIMESTAMP;
    END IF;

    RAISE NOTICE 'orders 表字段修复完成';
END $$;


-- ============================================
-- 3. 修复 commissions 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- order_no: 订单号
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'order_no') THEN
        ALTER TABLE commissions ADD COLUMN order_no VARCHAR(50);
    END IF;

    -- promoter_name: 推广员名称
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'promoter_name') THEN
        ALTER TABLE commissions ADD COLUMN promoter_name VARCHAR(100);
    END IF;

    -- order_amount: 订单金额
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'order_amount') THEN
        ALTER TABLE commissions ADD COLUMN order_amount NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- commission_rate: 佣金比例
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'commission_rate') THEN
        ALTER TABLE commissions ADD COLUMN commission_rate NUMERIC(5,2) DEFAULT 0;
    END IF;

    -- level: 佣金级别 (1=一级, 2=二级)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'level') THEN
        ALTER TABLE commissions ADD COLUMN level INTEGER DEFAULT 1;
    END IF;

    -- user_id: 用户ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'user_id') THEN
        ALTER TABLE commissions ADD COLUMN user_id VARCHAR(36);
    END IF;

    -- user_name: 用户名称
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'user_name') THEN
        ALTER TABLE commissions ADD COLUMN user_name VARCHAR(100);
    END IF;

    -- user_avatar: 用户头像
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'user_avatar') THEN
        ALTER TABLE commissions ADD COLUMN user_avatar VARCHAR(500);
    END IF;

    -- from_user_id: 来源用户ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'from_user_id') THEN
        ALTER TABLE commissions ADD COLUMN from_user_id VARCHAR(36);
    END IF;

    -- from_user_name: 来源用户名称
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'from_user_name') THEN
        ALTER TABLE commissions ADD COLUMN from_user_name VARCHAR(100);
    END IF;

    -- title: 佣金标题
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'title') THEN
        ALTER TABLE commissions ADD COLUMN title VARCHAR(200);
    END IF;

    -- pm: 收支类型 (1=收入, 0=支出)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'commissions' AND column_name = 'pm') THEN
        ALTER TABLE commissions ADD COLUMN pm INTEGER DEFAULT 1;
    END IF;

    RAISE NOTICE 'commissions 表字段修复完成';
END $$;

-- ============================================
-- 4. 修复 watch_rewards 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- coupon_id: 关联优惠券ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'watch_rewards' AND column_name = 'coupon_id') THEN
        ALTER TABLE watch_rewards ADD COLUMN coupon_id VARCHAR(36);
    END IF;

    RAISE NOTICE 'watch_rewards 表字段修复完成';
END $$;

-- ============================================
-- 5. 修复 user_coupons 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- coupon_id: 优惠券ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'user_coupons' AND column_name = 'coupon_id') THEN
        ALTER TABLE user_coupons ADD COLUMN coupon_id VARCHAR(36) NOT NULL DEFAULT '';
    END IF;

    -- used_order_id: 使用的订单ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'user_coupons' AND column_name = 'used_order_id') THEN
        ALTER TABLE user_coupons ADD COLUMN used_order_id VARCHAR(36);
    END IF;

    RAISE NOTICE 'user_coupons 表字段修复完成';
END $$;


-- ============================================
-- 6. 修复 order_items 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- total_amount: 商品总金额
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'order_items' AND column_name = 'total_amount') THEN
        ALTER TABLE order_items ADD COLUMN total_amount NUMERIC(10,2) DEFAULT 0;
    END IF;

    RAISE NOTICE 'order_items 表字段修复完成';
END $$;

-- ============================================
-- 7. 修复 coupons 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- min_price: 最低消费金额
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'min_price') THEN
        ALTER TABLE coupons ADD COLUMN min_price NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- receive_count: 已领取数量
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'receive_count') THEN
        ALTER TABLE coupons ADD COLUMN receive_count INTEGER DEFAULT 0;
    END IF;

    -- is_permanent: 是否永久有效
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'is_permanent') THEN
        ALTER TABLE coupons ADD COLUMN is_permanent BOOLEAN DEFAULT FALSE;
    END IF;

    -- use_start_time: 使用开始时间
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'use_start_time') THEN
        ALTER TABLE coupons ADD COLUMN use_start_time TIMESTAMP;
    END IF;

    -- use_end_time: 使用结束时间
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'use_end_time') THEN
        ALTER TABLE coupons ADD COLUMN use_end_time TIMESTAMP;
    END IF;

    -- coupon_type: 优惠券类型
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'coupon_type') THEN
        ALTER TABLE coupons ADD COLUMN coupon_type VARCHAR(20) DEFAULT 'general';
    END IF;

    -- sort: 排序
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'sort') THEN
        ALTER TABLE coupons ADD COLUMN sort INTEGER DEFAULT 0;
    END IF;

    -- total: 发放总量
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'total') THEN
        ALTER TABLE coupons ADD COLUMN total INTEGER DEFAULT 0;
    END IF;

    -- remain: 剩余数量
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'remain') THEN
        ALTER TABLE coupons ADD COLUMN remain INTEGER DEFAULT 0;
    END IF;

    -- scope: 使用范围
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'scope') THEN
        ALTER TABLE coupons ADD COLUMN scope VARCHAR(20) DEFAULT 'all';
    END IF;

    -- scope_ids: 适用商品/分类ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'scope_ids') THEN
        ALTER TABLE coupons ADD COLUMN scope_ids TEXT[];
    END IF;

    -- description: 优惠券描述
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'description') THEN
        ALTER TABLE coupons ADD COLUMN description TEXT;
    END IF;

    -- receive_type: 领取方式
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'receive_type') THEN
        ALTER TABLE coupons ADD COLUMN receive_type VARCHAR(20) DEFAULT 'manual';
    END IF;

    -- use_count: 已使用数量
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'use_count') THEN
        ALTER TABLE coupons ADD COLUMN use_count INTEGER DEFAULT 0;
    END IF;

    -- amount: 优惠金额
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'coupons' AND column_name = 'amount') THEN
        ALTER TABLE coupons ADD COLUMN amount NUMERIC(10,2) DEFAULT 0 NOT NULL;
    END IF;

    RAISE NOTICE 'coupons 表字段修复完成';
END $$;

-- ============================================
-- 8. 修复 brokerages 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- title: 佣金标题
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'brokerages' AND column_name = 'title') THEN
        ALTER TABLE brokerages ADD COLUMN title VARCHAR(200);
    END IF;

    -- user_id: 用户ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'brokerages' AND column_name = 'user_id') THEN
        ALTER TABLE brokerages ADD COLUMN user_id VARCHAR(36);
    END IF;

    -- link_id: 关联ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'brokerages' AND column_name = 'link_id') THEN
        ALTER TABLE brokerages ADD COLUMN link_id VARCHAR(36);
    END IF;

    -- mark: 备注
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'brokerages' AND column_name = 'mark') THEN
        ALTER TABLE brokerages ADD COLUMN mark TEXT;
    END IF;

    -- frozen_time: 冻结时间(天)
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'brokerages' AND column_name = 'frozen_time') THEN
        ALTER TABLE brokerages ADD COLUMN frozen_time INTEGER DEFAULT 0;
    END IF;

    -- thaw_time: 解冻时间
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'brokerages' AND column_name = 'thaw_time') THEN
        ALTER TABLE brokerages ADD COLUMN thaw_time TIMESTAMP;
    END IF;

    RAISE NOTICE 'brokerages 表字段修复完成';
END $$;

-- ============================================
-- 9. 修复 extracts 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- extract_type: 提现方式
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'extract_type') THEN
        ALTER TABLE extracts ADD COLUMN extract_type VARCHAR(20) DEFAULT 'wechat';
    END IF;

    -- bank_name: 银行名称
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'bank_name') THEN
        ALTER TABLE extracts ADD COLUMN bank_name VARCHAR(100);
    END IF;

    -- bank_code: 银行卡号
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'bank_code') THEN
        ALTER TABLE extracts ADD COLUMN bank_code VARCHAR(50);
    END IF;

    -- alipay_code: 支付宝账号
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'alipay_code') THEN
        ALTER TABLE extracts ADD COLUMN alipay_code VARCHAR(100);
    END IF;

    -- wechat_no: 微信号
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'wechat_no') THEN
        ALTER TABLE extracts ADD COLUMN wechat_no VARCHAR(100);
    END IF;

    -- real_name: 真实姓名
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'real_name') THEN
        ALTER TABLE extracts ADD COLUMN real_name VARCHAR(50);
    END IF;

    -- fail_msg: 失败原因
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'fail_msg') THEN
        ALTER TABLE extracts ADD COLUMN fail_msg TEXT;
    END IF;

    -- fail_time: 失败时间
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'fail_time') THEN
        ALTER TABLE extracts ADD COLUMN fail_time TIMESTAMP;
    END IF;

    -- balance: 提现前余额
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'balance') THEN
        ALTER TABLE extracts ADD COLUMN balance NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- user_id: 用户ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'user_id') THEN
        ALTER TABLE extracts ADD COLUMN user_id VARCHAR(36);
    END IF;

    -- user_name: 用户名称
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'user_name') THEN
        ALTER TABLE extracts ADD COLUMN user_name VARCHAR(100);
    END IF;

    -- user_phone: 用户手机
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'user_phone') THEN
        ALTER TABLE extracts ADD COLUMN user_phone VARCHAR(20);
    END IF;

    -- user_avatar: 用户头像
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'user_avatar') THEN
        ALTER TABLE extracts ADD COLUMN user_avatar VARCHAR(500);
    END IF;

    -- account_info: 账户信息JSON
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'account_info') THEN
        ALTER TABLE extracts ADD COLUMN account_info JSONB;
    END IF;

    -- bank_address: 开户行地址
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'bank_address') THEN
        ALTER TABLE extracts ADD COLUMN bank_address TEXT;
    END IF;

    -- wechat_code: 微信收款码
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'wechat_code') THEN
        ALTER TABLE extracts ADD COLUMN wechat_code VARCHAR(100);
    END IF;

    -- qrcode_url: 收款二维码URL
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'extracts' AND column_name = 'qrcode_url') THEN
        ALTER TABLE extracts ADD COLUMN qrcode_url VARCHAR(500);
    END IF;

    RAISE NOTICE 'extracts 表字段修复完成';
END $$;

-- ============================================
-- 完成
-- ============================================
DO $$ BEGIN RAISE NOTICE '所有表结构修复完成！'; END $$;


-- ============================================
-- 10. 修复 members 表 - 补充 brokerage_price 字段
-- ============================================
DO $$
BEGIN
    -- brokerage_price: 可用佣金
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'brokerage_price') THEN
        ALTER TABLE members ADD COLUMN brokerage_price NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- total_brokerage: 累计佣金
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'total_brokerage') THEN
        ALTER TABLE members ADD COLUMN total_brokerage NUMERIC(10,2) DEFAULT 0;
    END IF;

    -- policy_id: 佣金策略ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'members' AND column_name = 'policy_id') THEN
        ALTER TABLE members ADD COLUMN policy_id VARCHAR(36);
    END IF;

    RAISE NOTICE 'members 表 brokerage_price 等字段修复完成';
END $$;

-- ============================================
-- 11. 修复 roles 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- tenant_id: 租户ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'roles' AND column_name = 'tenant_id') THEN
        ALTER TABLE roles ADD COLUMN tenant_id VARCHAR(36);
    END IF;

    RAISE NOTICE 'roles 表字段修复完成';
END $$;

-- ============================================
-- 12. 修复 operators 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- role_id: 角色ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'operators' AND column_name = 'role_id') THEN
        ALTER TABLE operators ADD COLUMN role_id VARCHAR(36);
    END IF;

    -- permissions: 权限列表
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'operators' AND column_name = 'permissions') THEN
        ALTER TABLE operators ADD COLUMN permissions TEXT[];
    END IF;

    -- tenant_id: 租户ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'operators' AND column_name = 'tenant_id') THEN
        ALTER TABLE operators ADD COLUMN tenant_id VARCHAR(36);
    END IF;

    RAISE NOTICE 'operators 表字段修复完成';
END $$;

-- ============================================
-- 13. 修复 products 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- commission_rate: 佣金比例
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'products' AND column_name = 'commission_rate') THEN
        ALTER TABLE products ADD COLUMN commission_rate NUMERIC(5,2) DEFAULT 0;
    END IF;

    -- is_commission: 是否参与分销
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'products' AND column_name = 'is_commission') THEN
        ALTER TABLE products ADD COLUMN is_commission BOOLEAN DEFAULT FALSE;
    END IF;

    -- freight_type: 运费类型
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'products' AND column_name = 'freight_type') THEN
        ALTER TABLE products ADD COLUMN freight_type VARCHAR(20) DEFAULT 'template';
    END IF;

    -- unified_freight: 统一运费
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'products' AND column_name = 'unified_freight') THEN
        ALTER TABLE products ADD COLUMN unified_freight NUMERIC(10,2) DEFAULT 0;
    END IF;

    RAISE NOTICE 'products 表字段修复完成';
END $$;

-- ============================================
-- 14. 修复 promoters 表 - 添加缺失字段
-- ============================================
DO $$
BEGIN
    -- invite_code: 邀请码
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'promoters' AND column_name = 'invite_code') THEN
        ALTER TABLE promoters ADD COLUMN invite_code VARCHAR(50);
    END IF;

    -- level_id: 等级ID
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'promoters' AND column_name = 'level_id') THEN
        ALTER TABLE promoters ADD COLUMN level_id VARCHAR(36);
    END IF;

    -- total_sales: 总销售额
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'promoters' AND column_name = 'total_sales') THEN
        ALTER TABLE promoters ADD COLUMN total_sales NUMERIC(12,2) DEFAULT 0;
    END IF;

    -- withdrawn_amount: 已提现金额
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'promoters' AND column_name = 'withdrawn_amount') THEN
        ALTER TABLE promoters ADD COLUMN withdrawn_amount NUMERIC(12,2) DEFAULT 0;
    END IF;

    -- pending_amount: 待结算金额
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'promoters' AND column_name = 'pending_amount') THEN
        ALTER TABLE promoters ADD COLUMN pending_amount NUMERIC(12,2) DEFAULT 0;
    END IF;

    -- customer_count: 客户数量
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'promoters' AND column_name = 'customer_count') THEN
        ALTER TABLE promoters ADD COLUMN customer_count INTEGER DEFAULT 0;
    END IF;

    -- sub_promoter_count: 下级推广员数量
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
                   AND table_name = 'promoters' AND column_name = 'sub_promoter_count') THEN
        ALTER TABLE promoters ADD COLUMN sub_promoter_count INTEGER DEFAULT 0;
    END IF;

    RAISE NOTICE 'promoters 表字段修复完成';
END $$;

-- ============================================
-- 完成 V2
-- ============================================
DO $$ BEGIN RAISE NOTICE '所有表结构修复完成 V2！'; END $$;
