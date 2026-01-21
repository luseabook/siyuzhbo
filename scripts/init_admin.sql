-- Insert admin user with bcrypt hash for password "admin123"
-- Generated hash: $2a$12$BxNi2pgyZ/aOenY3o7xXHud4DlmXVJYOa734IKOuHRli975SYCmBm
INSERT INTO admin.users (username, password_hash, real_name, status) 
VALUES ('admin', '$2a$12$BxNi2pgyZ/aOenY3o7xXHud4DlmXVJYOa734IKOuHRli975SYCmBm', '超级管理员', 'active')
ON CONFLICT (username) DO UPDATE SET password_hash = EXCLUDED.password_hash;
