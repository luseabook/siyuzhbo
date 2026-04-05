import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd, print_result

client = connect()

cmds = [
    # 查看所有 public schema 表
    r"sudo -u postgres psql -d live_commerce -c '\dt public.*'",
    # 查看 tenant_configs
    "sudo -u postgres psql -d live_commerce -c 'SELECT tenant_id, prepaid_balance, traffic_quota, used_traffic, max_rooms FROM public.tenant_configs;'",
    # 查看 traffic_allocations
    "sudo -u postgres psql -d live_commerce -c 'SELECT * FROM public.traffic_allocations LIMIT 5;' 2>&1 || echo 'table not found'",
    # 查看 tenant_push_permissions  
    "sudo -u postgres psql -d live_commerce -c 'SELECT * FROM public.tenant_push_permissions LIMIT 5;' 2>&1 || echo 'table not found'",
    # 查看 tenants 表
    "sudo -u postgres psql -d live_commerce -c 'SELECT id, name, status FROM public.tenants;'",
]

for cmd in cmds:
    print(f"\n>>> {cmd[:60]}")
    out, err = run_cmd(client, cmd)
    print(out or "(no output)")
    if err and "could not change directory" not in err:
        print("ERR:", err[:200])

client.close()
