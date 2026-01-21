-- Red Packets Tables Migration
-- Run this script to add red packet support

-- Create red_packets table
CREATE TABLE IF NOT EXISTS red_packets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'random', -- random, fixed
    cashout_type VARCHAR(20) NOT NULL DEFAULT 'balance', -- balance, wechat
    total_amount DECIMAL(10, 2) NOT NULL,
    remain_amount DECIMAL(10, 2) NOT NULL,
    total_num INTEGER NOT NULL,
    remain_num INTEGER NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, sent, finished, expired
    room_id VARCHAR(100), -- live_rooms.id is VARCHAR
    scheduled_at TIMESTAMP,
    sent_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create red_packet_claims table
CREATE TABLE IF NOT EXISTS red_packet_claims (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    red_packet_id UUID NOT NULL REFERENCES red_packets(id) ON DELETE CASCADE,
    member_id UUID NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    claimed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_red_packets_status ON red_packets(status);
CREATE INDEX IF NOT EXISTS idx_red_packets_room_id ON red_packets(room_id);
CREATE INDEX IF NOT EXISTS idx_red_packets_created_at ON red_packets(created_at);
CREATE INDEX IF NOT EXISTS idx_red_packet_claims_packet_id ON red_packet_claims(red_packet_id);
CREATE INDEX IF NOT EXISTS idx_red_packet_claims_member_id ON red_packet_claims(member_id);

-- Add balance column to members table if not exists
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_name = 'members' AND column_name = 'balance') THEN
        ALTER TABLE members ADD COLUMN balance DECIMAL(10, 2) DEFAULT 0;
    END IF;
END $$;

COMMENT ON TABLE red_packets IS '红包表';
COMMENT ON COLUMN red_packets.type IS '红包类型: random-随机, fixed-固定';
COMMENT ON COLUMN red_packets.cashout_type IS '提现方式: balance-余额, wechat-微信零钱';
COMMENT ON COLUMN red_packets.status IS '状态: pending-待发送, sent-已发送, finished-已领完, expired-已过期';

COMMENT ON TABLE red_packet_claims IS '红包领取记录表';
