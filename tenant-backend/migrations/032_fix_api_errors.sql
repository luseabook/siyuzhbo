-- 修复小程序 API 错误
-- 1. 订单统计失败 - 添加 is_deleted 字段
-- 2. 优惠券查询失败 - 确保 coupons 表有 amount 字段
-- 3. 收藏列表失败 - 修复 images 字段类型问题

-- 1. 为 orders 表添加软删除字段
ALTER TABLE orders ADD COLUMN IF NOT EXISTS is_deleted BOOLEAN DEFAULT false;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;

-- 2. 确保 coupons 表有正确的字段
-- 检查并添加必要字段（如果不存在）
DO $$
BEGIN
    -- 添加 amount 字段
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'amount'
    ) THEN
        ALTER TABLE coupons ADD COLUMN amount DECIMAL(10,2) NOT NULL DEFAULT 0;
    END IF;
    
    -- 添加 min_amount 字段
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'min_amount'
    ) THEN
        ALTER TABLE coupons ADD COLUMN min_amount DECIMAL(10,2) NOT NULL DEFAULT 0;
    END IF;
    
    -- 添加 start_time 字段
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'start_time'
    ) THEN
        ALTER TABLE coupons ADD COLUMN start_time TIMESTAMP NOT NULL DEFAULT NOW();
    END IF;
    
    -- 添加 end_time 字段
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'end_time'
    ) THEN
        ALTER TABLE coupons ADD COLUMN end_time TIMESTAMP NOT NULL DEFAULT (NOW() + INTERVAL '30 days');
    END IF;
    
    -- 如果有 value 字段但没有 amount，从 value 复制数据
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'value'
    ) AND EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'amount'
    ) THEN
        UPDATE coupons SET amount = value WHERE amount = 0 AND value > 0;
    END IF;
    
    -- 如果有 min_price 字段但没有 min_amount，从 min_price 复制数据
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'min_price'
    ) AND EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'min_amount'
    ) THEN
        UPDATE coupons SET min_amount = min_price WHERE min_amount = 0 AND min_price > 0;
    END IF;
    
    -- 如果有 use_start_time 字段但没有 start_time，从 use_start_time 复制数据
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'use_start_time'
    ) AND EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'start_time'
    ) THEN
        UPDATE coupons SET start_time = use_start_time WHERE start_time IS NULL OR start_time = NOW();
    END IF;
    
    -- 如果有 use_end_time 字段但没有 end_time，从 use_end_time 复制数据
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'use_end_time'
    ) AND EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'coupons' AND column_name = 'end_time'
    ) THEN
        UPDATE coupons SET end_time = use_end_time WHERE end_time IS NULL;
    END IF;
END $$;

-- 3. 修复 products 表的 images 字段
-- 如果 images 是 TEXT 类型，转换为 TEXT[]
DO $$
DECLARE
    col_type TEXT;
BEGIN
    SELECT data_type INTO col_type
    FROM information_schema.columns 
    WHERE table_name = 'products' AND column_name = 'images';
    
    IF col_type = 'text' THEN
        -- 先备份数据
        ALTER TABLE products RENAME COLUMN images TO images_old;
        ALTER TABLE products ADD COLUMN images TEXT[];
        
        -- 尝试转换数据（如果是 JSON 格式的字符串）
        UPDATE products 
        SET images = CASE 
            WHEN images_old IS NULL THEN NULL
            WHEN images_old = '' THEN NULL
            WHEN images_old LIKE '[%' THEN 
                (SELECT ARRAY_AGG(elem::text) 
                 FROM jsonb_array_elements_text(images_old::jsonb) AS elem)
            ELSE ARRAY[images_old]
        END;
        
        ALTER TABLE products DROP COLUMN images_old;
    END IF;
END $$;

-- 4. 创建 coupons 表（如果不存在）
CREATE TABLE IF NOT EXISTS coupons (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'fixed',
    amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    min_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    max_discount DECIMAL(10,2),
    total_count INT NOT NULL DEFAULT 0,
    used_count INT NOT NULL DEFAULT 0,
    per_limit INT NOT NULL DEFAULT 1,
    start_time TIMESTAMP NOT NULL DEFAULT NOW(),
    end_time TIMESTAMP NOT NULL DEFAULT (NOW() + INTERVAL '30 days'),
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 5. 创建 user_coupons 表（如果不存在）
CREATE TABLE IF NOT EXISTS user_coupons (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    coupon_id VARCHAR(36) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'unused',
    used_at TIMESTAMP,
    used_order_id VARCHAR(36),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_coupons_user_id ON user_coupons(user_id);
CREATE INDEX IF NOT EXISTS idx_user_coupons_status ON user_coupons(user_id, status);

-- 6. 创建 user_collections 表（如果不存在）
CREATE TABLE IF NOT EXISTS user_collections (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(user_id, product_id)
);

CREATE INDEX IF NOT EXISTS idx_user_collections_user_id ON user_collections(user_id);
