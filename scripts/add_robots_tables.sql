-- 添加机器人相关表
-- 在租户 schema 中执行

-- 机器人库表
CREATE TABLE IF NOT EXISTS robots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nickname VARCHAR(100) NOT NULL,
    avatar VARCHAR(500),
    content JSONB DEFAULT '[]',
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 直播间机器人关联表
CREATE TABLE IF NOT EXISTS room_robots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID NOT NULL REFERENCES live_rooms(id) ON DELETE CASCADE,
    robot_id UUID NOT NULL REFERENCES robots(id) ON DELETE CASCADE,
    content JSONB DEFAULT NULL,
    auto_send BOOLEAN DEFAULT false,
    interval INTEGER DEFAULT 30,
    is_active BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(room_id, robot_id)
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_room_robots_room_id ON room_robots(room_id);
CREATE INDEX IF NOT EXISTS idx_room_robots_robot_id ON room_robots(robot_id);

-- 红包表
CREATE TABLE IF NOT EXISTS red_packets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) DEFAULT 'random',
    total_amount DECIMAL(10,2) NOT NULL,
    total_num INTEGER NOT NULL,
    remain_num INTEGER NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    room_id UUID REFERENCES live_rooms(id),
    sent_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 红包领取记录表
CREATE TABLE IF NOT EXISTS red_packet_claims (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    red_packet_id UUID NOT NULL REFERENCES red_packets(id) ON DELETE CASCADE,
    member_id UUID NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    claimed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_red_packets_room_id ON red_packets(room_id);
CREATE INDEX IF NOT EXISTS idx_red_packets_status ON red_packets(status);
CREATE INDEX IF NOT EXISTS idx_red_packet_claims_red_packet_id ON red_packet_claims(red_packet_id);
