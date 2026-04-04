"""查找服务日志和实际错误"""
import paramiko

SERVER = {"host": "43.248.133.150", "port": 22, "user": "root", "password": "***REMOVED***"}
DB_NAME = "live_commerce"
SCHEMA = "tenant_bcf6cccd721f11e7b82161a3ff4fcee6"

def run(client, cmd, timeout=20):
    _, stdout, stderr = client.exec_command(cmd, timeout=timeout)
    return stdout.read().decode("utf-8", errors="replace"), stderr.read().decode("utf-8", errors="replace")

def main():
    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    client.connect(SERVER["host"], port=22, username=SERVER["user"], password=SERVER["password"],
                   timeout=15, look_for_keys=False, allow_agent=False)
    print("Connected!\n")

    # 1. 查找服务进程
    out, _ = run(client, "ps aux | grep -E 'tenant|admin' | grep -v grep")
    print("=== Running processes ===")
    print(out)

    # 2. 查找日志文件
    out, _ = run(client, "find /opt /var/log /home -name '*.log' 2>/dev/null | grep -E 'tenant|chongou' | head -20")
    print("=== Log files ===")
    print(out)

    # 3. systemd 服务列表
    out, _ = run(client, "systemctl list-units --type=service --state=active 2>/dev/null | grep -E 'tenant|chongou|sub2'")
    print("=== Active services ===")
    print(out)

    # 4. 检查 room_products 是否有 sort_order 列（ListScreenProducts 用此列）
    out, _ = run(client, f"sudo -u postgres psql -d {DB_NAME} -c \"SELECT column_name FROM information_schema.columns WHERE table_schema='{SCHEMA}' AND table_name='room_products' AND column_name IN ('sort', 'sort_order')\"")
    print("=== sort/sort_order columns ===")
    print(out)

    # 5. 直接模拟 ListScreenProducts 的真实 SQL
    test_sql = f"""SELECT rp.id, rp.product_id, p.name, p.main_image, p.price,
           COALESCE(rp.live_price, p.price) as live_price,
           COALESCE(p.stock, 0) as stock, rp.sales_count,
           COALESCE(0, 0) as sales_amount,
           rp.sort_order, rp.is_online, rp.is_sold_out, rp.is_explaining,
           rp.created_at
    FROM {SCHEMA}.room_products rp
    LEFT JOIN {SCHEMA}.products p ON rp.product_id = p.id
    WHERE rp.room_id = '1e38072e-c4c4-44f7-9887-7327174d68d5'
    LIMIT 1"""
    out, err = run(client, f"sudo -u postgres psql -d {DB_NAME} -c \"{test_sql}\"")
    print("=== ListScreenProducts SQL test ===")
    print(out)
    if err: print("ERR:", err)

    # 6. 模拟 ListByRoom SQL（/rooms/{id}/products 接口）
    test_sql2 = f"""SELECT rp.id, rp.room_id, rp.product_id, rp.sort, rp.is_online, rp.is_explaining,
           COALESCE(rp.in_cart, false), rp.sales_count, rp.created_at,
           p.name, p.main_image, p.price
    FROM {SCHEMA}.room_products rp
    LEFT JOIN {SCHEMA}.products p ON rp.product_id = p.id
    WHERE rp.room_id = '1e38072e-c4c4-44f7-9887-7327174d68d5'
    ORDER BY rp.sort ASC, rp.created_at DESC
    LIMIT 20 OFFSET 0"""
    out, err = run(client, f"sudo -u postgres psql -d {DB_NAME} -c \"{test_sql2}\"")
    print("=== ListByRoom SQL test ===")
    print(out)
    if err: print("ERR:", err)

    client.close()

if __name__ == "__main__":
    main()
