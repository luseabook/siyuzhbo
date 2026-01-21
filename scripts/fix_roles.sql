UPDATE admin.roles 
SET permissions = '["tenant:view","tenant:create","tenant:edit","tenant:delete","user:view","user:create","user:edit","user:delete","role:view","role:manage","traffic:view","traffic:manage","system:config"]'::jsonb
WHERE name = 'super_admin';
