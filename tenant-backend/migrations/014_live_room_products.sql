-- 直播间商品关联表和"正在讲解"商品功能
-- 核心功能：主播讲解商品时，观众能快速下单

SET search_path TO tenant_dev_tenant_001;

-- 直播间商品关联表
CREATE TABLE IF NOT EXISTS room_products (
    id VARCHAR(36) PRIMARY KEY,
    room_id VARCHAR(36) NOT NULL REFERENCES live_rooms(id),
    product_id VARCHAR(36) NOT NULL REFERENCES products(id),
    sort_order INT DEFAULT 0, -- 排序
    is_featured BOOLEAN DEFAULT false, -- 是否主推商品
    explain_count INT DEFAULT 0, -- 讲解次数
    click_count INT DEFAULT 0, -- 点击次数
    order_count INT DEFAULT 0, -- 下单次数
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(room_id, product_id)
);

CREATE INDEX idx_room_products_room_id ON room_products(room_id);
CREATE INDEX idx_room_products_product_id ON room_products(product_id);

-- 给直播间表添加"正在讲解"商品字段
ALTER TABLE live_rooms ADD COLUMN IF NOT EXISTS current_product_id VARCHAR(36);
ALTER TABLE live_rooms ADD COLUMN IF NOT EXISTS current_product_start_at TIMESTAMP;

-- 商品讲解记录表（用于回放时跳转到讲解时间点）
CREATE TABLE IF NOT EXISTS product_explain_logs (
    id VARCHAR(36) PRIMARY KEY,
    room_id VARCHAR(36) NOT NULL REFERENCES live_rooms(id),
    product_id VARCHAR(36) NOT NULL REFERENCES products(id),
    start_time INT NOT NULL, -- 开始讲解的时间点（秒，相对于直播开始）
    end_time INT, -- 结束讲解的时间点
    duration INT, -- 讲解时长（秒）
    click_count INT DEFAULT 0, -- 该时段点击次数
    order_count INT DEFAULT 0, -- 该时段下单次数
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_product_explain_logs_room_id ON product_explain_logs(room_id);
CREATE INDEX idx_product_explain_logs_product_id ON product_explain_logs(product_id);
CREATE INDEX idx_product_explain_logs_start_time ON product_explain_logs(room_id, start_time);

-- 直播间实时统计表
CREATE TABLE IF NOT EXISTS room_realtime_stats (
    id VARCHAR(36) PRIMARY KEY,
    room_id VARCHAR(36) NOT NULL UNIQUE REFERENCES live_rooms(id),
    online_count INT DEFAULT 0, -- 当前在线人数
    total_viewers INT DEFAULT 0, -- 累计观看人数
    like_count INT DEFAULT 0, -- 点赞数
    comment_count INT DEFAULT 0, -- 评论数
    share_count INT DEFAULT 0, -- 分享数
    order_count INT DEFAULT 0, -- 下单数
    order_amount DECIMAL(12,2) DEFAULT 0, -- 下单金额
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_room_realtime_stats_room_id ON room_realtime_stats(room_id);

RESET search_path;

COMMENT ON TABLE tenant_dev_tenant_001.room_products IS '直播间商品关联表';
COMMENT ON TABLE tenant_dev_tenant_001.product_explain_logs IS '商品讲解记录表，用于回放跳转';
COMMENT ON TABLE tenant_dev_tenant_001.room_realtime_stats IS '直播间实时统计表';
COMMENT ON COLUMN tenant_dev_tenant_001.live_rooms.current_product_id IS '正在讲解的商品ID';
