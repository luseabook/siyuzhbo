-- 修复红包表结构
-- 将旧表结构迁移到新表结构

-- 检查并添加缺失的列
DO $$
DECLARE
    v_schema TEXT;
BEGIN
    FOR v_schema IN SELECT nspname FROM pg_namespace WHERE nspname LIKE 'tenant_%'
    LOOP
        -- 添加 cashout_type 列
        EXECUTE format('
            ALTER TABLE %I.red_packets 
            ADD COLUMN IF NOT EXISTS cashout_type VARCHAR(20) NOT NULL DEFAULT ''balance''
        ', v_schema);
        
        -- 添加 remain_amount 列
        EXECUTE format('
            ALTER TABLE %I.red_packets 
            ADD COLUMN IF NOT EXISTS remain_amount DECIMAL(10,2)
        ', v_schema);
        
        -- 添加 total_num 列 (如果不存在)
        EXECUTE format('
            ALTER TABLE %I.red_packets 
            ADD COLUMN IF NOT EXISTS total_num INTEGER
        ', v_schema);
        
        -- 添加 remain_num 列 (如果不存在)
        EXECUTE format('
            ALTER TABLE %I.red_packets 
            ADD COLUMN IF NOT EXISTS remain_num INTEGER
        ', v_schema);
        
        -- 添加 room_id 列
        EXECUTE format('
            ALTER TABLE %I.red_packets 
            ADD COLUMN IF NOT EXISTS room_id VARCHAR(100)
        ', v_schema);
        
        -- 添加 scheduled_at 列
        EXECUTE format('
            ALTER TABLE %I.red_packets 
            ADD COLUMN IF NOT EXISTS scheduled_at TIMESTAMP
        ', v_schema);
        
        -- 添加 sent_at 列
        EXECUTE format('
            ALTER TABLE %I.red_packets 
            ADD COLUMN IF NOT EXISTS sent_at TIMESTAMP
        ', v_schema);
        
        -- 如果有 total_count 列，复制数据到 total_num
        EXECUTE format('
            UPDATE %I.red_packets 
            SET total_num = COALESCE(total_num, total_count)
            WHERE total_num IS NULL AND EXISTS (
                SELECT 1 FROM information_schema.columns 
                WHERE table_schema = %L AND table_name = ''red_packets'' AND column_name = ''total_count''
            )
        ', v_schema, v_schema);
        
        -- 设置 remain_num 默认值
        EXECUTE format('
            UPDATE %I.red_packets 
            SET remain_num = COALESCE(remain_num, total_num - COALESCE(claimed_count, 0))
            WHERE remain_num IS NULL
        ', v_schema);
        
        -- 设置 remain_amount 默认值
        EXECUTE format('
            UPDATE %I.red_packets 
            SET remain_amount = COALESCE(remain_amount, total_amount - COALESCE(claimed_amount, 0))
            WHERE remain_amount IS NULL
        ', v_schema);
        
        -- 设置 NOT NULL 约束
        EXECUTE format('
            ALTER TABLE %I.red_packets 
            ALTER COLUMN total_num SET NOT NULL,
            ALTER COLUMN remain_num SET NOT NULL,
            ALTER COLUMN remain_amount SET NOT NULL
        ', v_schema);
        
        -- 创建 red_packet_claims 表（如果不存在）
        EXECUTE format('
            CREATE TABLE IF NOT EXISTS %I.red_packet_claims (
                id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                red_packet_id VARCHAR(36) NOT NULL,
                member_id VARCHAR(36) NOT NULL,
                amount DECIMAL(10, 2) NOT NULL,
                claimed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
            )
        ', v_schema);
        
        -- 创建索引
        EXECUTE format('CREATE INDEX IF NOT EXISTS idx_red_packets_status ON %I.red_packets(status)', v_schema);
        EXECUTE format('CREATE INDEX IF NOT EXISTS idx_red_packets_room_id ON %I.red_packets(room_id)', v_schema);
        EXECUTE format('CREATE INDEX IF NOT EXISTS idx_red_packet_claims_packet_id ON %I.red_packet_claims(red_packet_id)', v_schema);
        EXECUTE format('CREATE INDEX IF NOT EXISTS idx_red_packet_claims_member_id ON %I.red_packet_claims(member_id)', v_schema);
        
        RAISE NOTICE 'Fixed red_packets table in schema: %', v_schema;
    END LOOP;
END $$;
