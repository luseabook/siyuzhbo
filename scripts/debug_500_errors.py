"""检查 room_products 和 room_robots 表结构，并测试查询"""
import paramiko

SERVER = {"host": "43.248.133.150", "port": 22, "user": "root", "password": "***REMOVED***"}
DB_NAME = "live_commerce"

def run_sql(client, sql):
    cmd = f"sudo -u postgres psql -d {DB_NAME} -c \"{sql}\""
    _, stdout, stderr = client.exec_command(cmd, timeout=30)
    out = stdout.read().decode("utf-8", errors="replace")
    err = stderr.read().decode("utf-8", errors="replace")
    return out, err

def main():
    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    client.connect(SERVER["host"], port=22, username=SERVER["user"], password=SERVER["password"],
                   timeout=15, look_for_keys=False, allow_agent=False)
    print("Connected!\n")

    # 找到租户 schema
    out, err = run_sql(client, "SELECT nspname FROM pg_namespace WHERE nspname LIKE 'tenant_%'")
    print("=== Tenant Schemas ===")
    print(out)

    # 先提取 schema 名
    schema = None
    for line in out.splitlines():
        line = line.strip()
        if line.startswith("tenant_") and not line.startswith("tenant_--"):
            schema = line
            break

    if not schema:
        print("No tenant schema found!")
        client.close()
        return

    print(f"Using schema: {schema}\n")

    # 检查 room_products 列
    out, err = run_sql(client, f"SELECT column_name, data_type, column_default FROM information_schema.columns WHERE table_schema = '{schema}' AND table_name = 'room_products' ORDER BY ordinal_position")
    print("=== room_products columns ===")
    print(out)
    if err: print("ERR:", err)

    # 检查 room_robots 列
    out, err = run_sql(client, f"SELECT column_name, data_type FROM information_schema.columns WHERE table_schema = '{schema}' AND table_name = 'room_robots' ORDER BY ordinal_position")
    print("=== room_robots columns ===")
    print(out)
    if err: print("ERR:", err)

    # 测试 robots 列表查询（模拟出错的接口）
    out, err = run_sql(client, f"SELECT rr.id, rr.robot_id, r.nickname, r.avatar, r.content, rr.content as room_content, rr.auto_send, rr.send_interval, COALESCE(rr.is_active, false) as is_active FROM {schema}.room_robots rr LEFT JOIN {schema}.robots r ON rr.robot_id = r.id WHERE rr.room_id = 'test-room-id' ORDER BY rr.created_at DESC")
    print("=== Test robots query ===")
    print(out)
    if err: print("ERR:", err)

    # 测试 room products 查询（模拟出错的接口）
    out, err = run_sql(client, f"SELECT rp.id, rp.room_id, rp.product_id, rp.sort, rp.is_online, rp.is_explaining, COALESCE(rp.in_cart, false), rp.sales_count, rp.created_at, p.name, p.main_image, p.price FROM {schema}.room_products rp LEFT JOIN {schema}.products p ON rp.product_id = p.id WHERE rp.room_id = '1e38072e-c4c4-44f7-9887-7327174d68d5' LIMIT 3")
    print("=== Test room products query ===")
    print(out)
    if err: print("ERR:", err)

    # 查看后端服务日志（最近20行）
    _, stdout, stderr = client.exec_command("journalctl -u tenant-backend --no-pager -n 30 --since '5 minutes ago' 2>/dev/null || tail -n 30 /opt/chongou/tenant/logs/*.log 2>/dev/null | head -60", timeout=15)
    out = stdout.read().decode("utf-8", errors="replace")
    print("=== Recent tenant logs ===")
    print(out[:3000])

    client.close()

if __name__ == "__main__":
    main()
