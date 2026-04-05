import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()

# 查看 operator_auth_service 如何处理密码以便生成正确的 hash
# tenant 密码同样是 bcrypt，从服务代码确认
# 先查看当前 operator 账号
sql = """
SELECT id, username, phone, real_name, status, tenant_id 
FROM public.tenant_operator_accounts;
"""
cmd = f"sudo -u postgres psql -d live_commerce -c \"{sql}\""
out, err = run_cmd(client, cmd)
print("Operator accounts:")
print(out)

# 查看 tenant 表
sql2 = "SELECT id, name, status FROM public.tenants;"
cmd2 = f"sudo -u postgres psql -d live_commerce -c \"{sql2}\""
out2, err2 = run_cmd(client, cmd2)
print("Tenants:")
print(out2)

# 查新 tenant backend 二进制是否存在
out3, _ = run_cmd(client, "ls -la /opt/chongou/tenant/bin/; ls -la /root/ | grep tenant")
print("Tenant bin:")
print(out3)

client.close()
