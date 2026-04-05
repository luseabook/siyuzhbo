"""
全面诊断：
1. 检查租户 schema 中的 operator 账号
2. 检查 server 上当前运行的 tenant binary 有没有 operator/login 路由
3. 检查能否直接测试 /api/v1/public/operator/login
"""
import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd, run_sql_safe

client = connect()
tenant_id = 'bcf6cccd721f11e7b82161a3ff4fcee6'
schema = f"tenant_{tenant_id}"

print("=" * 60)
print("1. 检查租户 schema operator 账号")
print("=" * 60)

sql = f"SELECT id, username, name, phone, role, status FROM {schema}.operators;"
cmd = f"sudo -u postgres psql -d live_commerce -c \"{sql}\""
out, err = run_cmd(client, cmd)
print(out)
if err:
    print("STDERR:", err)

print("\n" + "=" * 60)
print("2. 检查 schema 下所有表")
print("=" * 60)
sql2 = f"SELECT tablename FROM pg_tables WHERE schemaname = '{schema}' ORDER BY tablename;"
cmd2 = f"sudo -u postgres psql -d live_commerce -c \"{sql2}\""
out2, err2 = run_cmd(client, cmd2)
print(out2[:3000] if len(out2) > 3000 else out2)

print("\n" + "=" * 60)
print("3. 当前 tenant-backend 进程信息")
print("=" * 60)
out3, _ = run_cmd(client, "ps aux | grep tenant | grep -v grep")
print(out3)

print("\n" + "=" * 60)
print("4. tenant-backend 服务状态")
print("=" * 60)
out4, _ = run_cmd(client, "systemctl status tenant 2>&1 | head -20 || systemctl status tenant-backend 2>&1 | head -20")
print(out4)

print("\n" + "=" * 60)
print("5. 直接测试 operator/login API")
print("=" * 60)
out5, _ = run_cmd(client, "curl -s -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:8080/api/v1/public/operator/login -H 'Content-Type: application/json' -d '{\"username\":\"13900000001\",\"password\":\"test\"}'")
print("HTTP code:", out5)
out5b, _ = run_cmd(client, "curl -s -X POST http://127.0.0.1:8080/api/v1/public/operator/login -H 'Content-Type: application/json' -d '{\"username\":\"13900000001\",\"password\":\"test\"}'")
print("Response:", out5b)

client.close()
