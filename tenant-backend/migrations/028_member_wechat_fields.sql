-- 会员表添加微信相关字段
-- 用于支持微信小程序和公众号登录

-- 微信小程序 openid
ALTER TABLE members ADD COLUMN IF NOT EXISTS wx_openid VARCHAR(100);

-- 微信公众号 openid（H5登录）
ALTER TABLE members ADD COLUMN IF NOT EXISTS wx_mp_openid VARCHAR(100);

-- 微信 unionid（用于关联多个应用）
ALTER TABLE members ADD COLUMN IF NOT EXISTS wx_unionid VARCHAR(100);

-- 微信 session_key（用于解密用户信息）
ALTER TABLE members ADD COLUMN IF NOT EXISTS wx_session_key VARCHAR(200);

-- 注册来源
ALTER TABLE members ADD COLUMN IF NOT EXISTS register_source VARCHAR(50);

-- 软删除字段
ALTER TABLE members ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_members_wx_openid ON members(wx_openid);
CREATE INDEX IF NOT EXISTS idx_members_wx_unionid ON members(wx_unionid);
CREATE INDEX IF NOT EXISTS idx_members_deleted_at ON members(deleted_at);

-- 添加注释
COMMENT ON COLUMN members.wx_openid IS '微信小程序openid';
COMMENT ON COLUMN members.wx_mp_openid IS '微信公众号openid';
COMMENT ON COLUMN members.wx_unionid IS '微信unionid';
COMMENT ON COLUMN members.wx_session_key IS '微信session_key';
COMMENT ON COLUMN members.register_source IS '注册来源: phone/miniprogram/wechat';
COMMENT ON COLUMN members.deleted_at IS '软删除时间';
