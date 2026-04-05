import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()

cmds = [
    # 检查 tenant backend 版本/构建时间
    "ls -la /opt/chongou/tenant/bin/",
    # 查看运行中进程的详情
    "ps aux | grep tenant | grep -v grep",
    # 查看 operator 账号
    "sudo -u postgres psql -d live_commerce -c 'SELECT id, username, phone, status FROM public.tenant_operator_accounts LIMIT 10;'",
    # 查看 nginx 中 operator login 的路由
    "grep -r 'operator/login\\|public/login' /www/server/panel/vhost/nginx/ 2>/dev/null | head -20",
    "grep -r 'operator/login\\|public/login' /etc/nginx/ 2>/dev/null | head -20",
]

for cmd in cmds:
    print(f"\n>>> {cmd[:70]}")
    out, err = run_cmd(client, cmd)
    print(out or "(no output)")
    if err and "could not change directory" not in err:
        print("ERR:", err[:300])

client.close()
