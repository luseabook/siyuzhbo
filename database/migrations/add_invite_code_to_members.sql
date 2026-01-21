-- 添加邀请码和推广时间字段到 members 表
-- 执行命令 (在宝塔终端运行):
-- PGPASSWORD='***REMOVED***' psql -h pgm-bp1srt41c0ppoe1k.pg.rds.aliyuncs.com -p 5432 -U live_user -d live_commerce -c "SET search_path TO tenant_69947e17bf10cf53de12a6082a1fe610; ALTER TABLE members ADD COLUMN IF NOT EXISTS invite_code VARCHAR(20); ALTER TABLE members ADD COLUMN IF NOT EXISTS spread_time TIMESTAMP; ALTER TABLE members ADD COLUMN IF NOT EXISTS promoter_time TIMESTAMP; ALTER TABLE members ADD COLUMN IF NOT EXISTS is_promoter INT DEFAULT 0; ALTER TABLE members ADD COLUMN IF NOT EXISTS agent_level VARCHAR(36); ALTER TABLE members ADD COLUMN IF NOT EXISTS brokerage_price DECIMAL(10,2) DEFAULT 0; CREATE UNIQUE INDEX IF NOT EXISTS idx_members_invite_code ON members(invite_code) WHERE invite_code IS NOT NULL;"

-- 或者分步执行:
SET search_path TO tenant_69947e17bf10cf53de12a6082a1fe610;

-- 添加 invite_code 字段（邀请码）
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
                   AND table_name = 'members' 
                   AND column_name = 'invite_code') THEN
        ALTER TABLE members ADD COLUMN invite_code VARCHAR(20);
        CREATE UNIQUE INDEX IF NOT EXISTS idx_members_invite_code ON members(invite_code) WHERE invite_code IS NOT NULL;
        RAISE NOTICE 'Added invite_code column to members table';
    ELSE
        RAISE NOTICE 'invite_code column already exists';
    END IF;
END $$;

-- 添加 spread_time 字段（绑定推广人时间）
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
                   AND table_name = 'members' 
                   AND column_name = 'spread_time') THEN
        ALTER TABLE members ADD COLUMN spread_time TIMESTAMP;
        RAISE NOTICE 'Added spread_time column to members table';
    ELSE
        RAISE NOTICE 'spread_time column already exists';
    END IF;
END $$;

-- 添加 promoter_time 字段（成为推广员时间）
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
                   AND table_name = 'members' 
                   AND column_name = 'promoter_time') THEN
        ALTER TABLE members ADD COLUMN promoter_time TIMESTAMP;
        RAISE NOTICE 'Added promoter_time column to members table';
    ELSE
        RAISE NOTICE 'promoter_time column already exists';
    END IF;
END $$;

-- 添加 is_promoter 字段（推广员状态: 0=未申请, 1=已通过, 2=待审核, 3=已拒绝）
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
                   AND table_name = 'members' 
                   AND column_name = 'is_promoter') THEN
        ALTER TABLE members ADD COLUMN is_promoter INT DEFAULT 0;
        RAISE NOTICE 'Added is_promoter column to members table';
    ELSE
        RAISE NOTICE 'is_promoter column already exists';
    END IF;
END $$;

-- 添加 agent_level 字段（推广员等级）
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
                   AND table_name = 'members' 
                   AND column_name = 'agent_level') THEN
        ALTER TABLE members ADD COLUMN agent_level VARCHAR(36);
        RAISE NOTICE 'Added agent_level column to members table';
    ELSE
        RAISE NOTICE 'agent_level column already exists';
    END IF;
END $$;

-- 添加 brokerage_price 字段（佣金余额）
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
                   AND table_name = 'members' 
                   AND column_name = 'brokerage_price') THEN
        ALTER TABLE members ADD COLUMN brokerage_price DECIMAL(10,2) DEFAULT 0;
        RAISE NOTICE 'Added brokerage_price column to members table';
    ELSE
        RAISE NOTICE 'brokerage_price column already exists';
    END IF;
END $$;

-- 验证字段
SELECT column_name, data_type, is_nullable 
FROM information_schema.columns 
WHERE table_schema = 'tenant_69947e17bf10cf53de12a6082a1fe610' 
AND table_name = 'members'
AND column_name IN ('invite_code', 'spread_time', 'promoter_time', 'is_promoter', 'agent_level', 'brokerage_price');
