import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd, run_sql_safe

client = connect()

tenant_id = 'bcf6cccd721f11e7b82161a3ff4fcee6'
schema = f"tenant_{tenant_id}"

# 为张爽(***REMOVED***)设置密码为 ***REMOVED***
# $2b$ prefix 转为 $2a$ (Go 的 bcrypt 用 $2a$)
# 实际上 Go 的 bcrypt 也支持 $2b$ 哈希，但为了兼容生成 $2a$ 版本
import bcrypt
pw = '***REMOVED***'
h = bcrypt.hashpw(pw.encode(), bcrypt.gensalt(rounds=10)).decode()
print(f"Generated hash: {h}")

sql = f"""
UPDATE {schema}.operators 
SET password = '{h}', updated_at = NOW()
WHERE username = '***REMOVED***';
"""
print("Updating password...")
out, err = run_sql_safe(client, f"""
UPDATE {schema}.operators 
SET password = '{h}', updated_at = NOW()
WHERE username = '***REMOVED***';
""")
print("Result:", out)
if err.strip() and 'Permission denied' not in err:
    print("Error:", err)

# 验证: 查询记录
out2, _ = run_cmd(client, f"sudo -u postgres psql -d live_commerce -c \"SELECT id, username, name, role, status, LEFT(password, 20) as pw_prefix FROM {schema}.operators;\"")
print("After update:\n", out2)

client.close()
