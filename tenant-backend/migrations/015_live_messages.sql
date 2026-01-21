-- 直播间弹幕和互动消息表
-- 高并发场景建议用 Redis 缓存 + 异步落库

SET search_path TO tenant_dev_tenant_001;

-- 直播间消息表
CREATE TABLE IF NOT EXISTS room_messages (
    id VARCHAR(36) PRIMARY KEY,
    room_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36),
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    msg_type VARCHAR(20) NOT NULL DEFAULT 'text', -- text(文字), gift(礼物), enter(进入), like(点赞), share(分享), system(系统)
    content TEXT,
    extra JSONB, -- 扩展数据，如礼物信息
    is_top BOOLEAN DEFAULT false, -- 是否置顶
    is_hidden BOOLEAN DEFAULT false, -- 是否隐藏（违规）
    time_offset INT, -- 相对直播开始的时间偏移（秒），用于回放
    created_at TIMESTAMP DEFAULT NOW()
);

-- 分区表按时间分区（可选，数据量大时启用）
CREATE INDEX idx_room_messages_room_id ON room_messages(room_id);
CREATE INDEX idx_room_messages_created_at ON room_messages(room_id, created_at);
CREATE INDEX idx_room_messages_type ON room_messages(room_id, msg_type);

-- 直播间礼物表
CREATE TABLE IF NOT EXISTS gifts (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    icon VARCHAR(500) NOT NULL,
    price DECIMAL(10,2) NOT NULL, -- 价格（虚拟币）
    animation VARCHAR(500), -- 动画效果URL
    sort_order INT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW()
);

-- 礼物记录表
CREATE TABLE IF NOT EXISTS gift_logs (
    id VARCHAR(36) PRIMARY KEY,
    room_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    gift_id VARCHAR(36) NOT NULL REFERENCES gifts(id),
    quantity INT NOT NULL DEFAULT 1,
    total_price DECIMAL(10,2) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_gift_logs_room_id ON gift_logs(room_id);
CREATE INDEX idx_gift_logs_member_id ON gift_logs(member_id);

-- 直播间敏感词表
CREATE TABLE IF NOT EXISTS room_filter_words (
    id VARCHAR(36) PRIMARY KEY,
    word VARCHAR(100) NOT NULL,
    replace_with VARCHAR(100) DEFAULT '***', -- 替换为
    is_block BOOLEAN DEFAULT false, -- 是否直接屏蔽消息
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(word)
);

CREATE INDEX idx_room_filter_words_word ON room_filter_words(word);

-- 直播间用户表（记录用户进出）
CREATE TABLE IF NOT EXISTS room_viewers (
    id VARCHAR(36) PRIMARY KEY,
    room_id VARCHAR(36) NOT NULL,
    member_id VARCHAR(36) NOT NULL,
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    enter_at TIMESTAMP NOT NULL DEFAULT NOW(),
    leave_at TIMESTAMP,
    watch_duration INT DEFAULT 0, -- 观看时长（秒）
    is_online BOOLEAN DEFAULT true,
    UNIQUE(room_id, member_id)
);

CREATE INDEX idx_room_viewers_room_id ON room_viewers(room_id);
CREATE INDEX idx_room_viewers_member_id ON room_viewers(member_id);
CREATE INDEX idx_room_viewers_online ON room_viewers(room_id, is_online);

RESET search_path;

COMMENT ON TABLE tenant_dev_tenant_001.room_messages IS '直播间消息表';
COMMENT ON TABLE tenant_dev_tenant_001.gifts IS '礼物配置表';
COMMENT ON TABLE tenant_dev_tenant_001.gift_logs IS '礼物记录表';
COMMENT ON TABLE tenant_dev_tenant_001.room_filter_words IS '直播间敏感词表';
COMMENT ON TABLE tenant_dev_tenant_001.room_viewers IS '直播间观众表';
