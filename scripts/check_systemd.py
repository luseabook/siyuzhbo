import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()

# 有 SYSTEMD_EXEC_PID 说明是 systemd 管理
out1, _ = run_cmd(client, "systemctl list-units --type=service | grep -iE 'tenant|live|commerce'")
print("Services:\n", out1)

out2, _ = run_cmd(client, "find /etc/systemd/system/ -type f | head -20")
print("Service files:\n", out2)

out3, _ = run_cmd(client, "ls -la /opt/chongou/tenant/config/")
print("Config dir:\n", out3)

out4, _ = run_cmd(client, "cat /opt/chongou/tenant/config/config.yaml")
print("Config yaml:\n", out4)

out5, _ = run_cmd(client, "grep -r 'tenant' /etc/systemd/system/ 2>/dev/null | head -10")
print("grep systemd for tenant:\n", out5)

# 查看所有 systemd service 文件
out6, _ = run_cmd(client, "ls /etc/systemd/system/*.service 2>/dev/null | head -20")
print("All services:\n", out6)

client.close()
