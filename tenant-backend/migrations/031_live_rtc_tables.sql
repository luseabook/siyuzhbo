-- 031: 直播连麦功能表迁移
-- 创建 live_rtc_sessions, live_rtc_participants, live_rtc_requests 表

-- 创建一个函数来为指定 schema 创建连麦相关表
CREATE OR REPLACE FUNCTION create_live_rtc_tables(schema_name TEXT) RETURNS VOID AS $$
BEGIN
    -- 设置 search_path
    EXECUTE format('SET search_path TO %I, public', schema_name);
    
    -- 连麦会话表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.live_rtc_sessions (
            id VARCHAR(36) PRIMARY KEY,
            tenant_id VARCHAR(36) NOT NULL,
            room_id VARCHAR(36) NOT NULL,
            
            -- 会话信息
            session_type VARCHAR(20) DEFAULT ''one_to_one'' CHECK (session_type IN (''one_to_one'', ''multi'')),
            max_participants INT DEFAULT 2 CHECK (max_participants >= 2 AND max_participants <= 6),
            status VARCHAR(20) DEFAULT ''waiting'' CHECK (status IN (''waiting'', ''active'', ''ended'')),
            
            -- 主播信息
            anchor_user_id VARCHAR(36) NOT NULL,
            anchor_stream_id VARCHAR(100),
            
            -- 邀请码
            invite_code VARCHAR(20),
            invite_code_expires_at TIMESTAMP,
            
            started_at TIMESTAMP,
            ended_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 创建索引
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_rtc_sessions_room_status ON %I.live_rtc_sessions(room_id, status)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_rtc_sessions_invite_code ON %I.live_rtc_sessions(invite_code)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_rtc_sessions_tenant_id ON %I.live_rtc_sessions(tenant_id)', schema_name);

    -- 连麦参与者表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.live_rtc_participants (
            id VARCHAR(36) PRIMARY KEY,
            session_id VARCHAR(36) NOT NULL,
            user_id VARCHAR(36) NOT NULL,
            
            role VARCHAR(20) NOT NULL CHECK (role IN (''anchor'', ''guest'')),
            stream_id VARCHAR(100),
            
            status VARCHAR(20) DEFAULT ''invited'' CHECK (status IN (''invited'', ''requesting'', ''connected'', ''disconnected'')),
            
            video_enabled BOOLEAN DEFAULT TRUE,
            audio_enabled BOOLEAN DEFAULT TRUE,
            
            joined_at TIMESTAMP,
            left_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 创建索引
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_rtc_participants_session ON %I.live_rtc_participants(session_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_rtc_participants_user ON %I.live_rtc_participants(user_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_rtc_participants_status ON %I.live_rtc_participants(session_id, status)', schema_name);

    -- 连麦申请表
    EXECUTE format('
        CREATE TABLE IF NOT EXISTS %I.live_rtc_requests (
            id VARCHAR(36) PRIMARY KEY,
            tenant_id VARCHAR(36) NOT NULL,
            room_id VARCHAR(36) NOT NULL,
            user_id VARCHAR(36) NOT NULL,
            
            request_type VARCHAR(20) NOT NULL CHECK (request_type IN (''apply'', ''invite'')),
            invite_code VARCHAR(20),
            
            status VARCHAR(20) DEFAULT ''pending'' CHECK (status IN (''pending'', ''approved'', ''rejected'', ''cancelled'', ''expired'')),
            
            processed_by VARCHAR(36),
            processed_at TIMESTAMP,
            reject_reason VARCHAR(200),
            
            expires_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        )', schema_name);
    
    -- 创建索引
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_rtc_requests_room_status ON %I.live_rtc_requests(room_id, status)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_rtc_requests_user ON %I.live_rtc_requests(user_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_rtc_requests_tenant_id ON %I.live_rtc_requests(tenant_id)', schema_name);
    EXECUTE format('CREATE INDEX IF NOT EXISTS idx_rtc_requests_expires_at ON %I.live_rtc_requests(expires_at)', schema_name);

    RAISE NOTICE 'Live RTC tables created for schema: %', schema_name;
END;
$$ LANGUAGE plpgsql;

-- 为所有租户 schema 创建连麦表
DO $$
DECLARE
    schema_rec RECORD;
BEGIN
    FOR schema_rec IN 
        SELECT schema_name FROM information_schema.schemata 
        WHERE schema_name LIKE 'tenant_%'
    LOOP
        PERFORM create_live_rtc_tables(schema_rec.schema_name);
    END LOOP;
END $$;

-- 确保开发租户 schema 存在并创建表
DO $$
BEGIN
    -- 为开发租户创建连麦表（如果 schema 存在）
    IF EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'tenant_dev_tenant_001') THEN
        PERFORM create_live_rtc_tables('tenant_dev_tenant_001');
    END IF;
END $$;

-- 清理函数
DROP FUNCTION IF EXISTS create_live_rtc_tables(TEXT);

SELECT 'Live RTC tables migration completed!' as result;
