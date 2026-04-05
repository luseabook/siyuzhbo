"""
上传 tenant-backend 新 binary 并重启服务
"""
import sys
import os
import stat
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()

print("=" * 60)
print("1. 检查当前进程和启动方式")
print("=" * 60)
out, _ = run_cmd(client, "ps aux | grep tenant | grep -v grep")
print(out)

# 检查是否有 supervisor 或 Baota 的进程管理
out2, _ = run_cmd(client, "cat /root/start_tenant.sh 2>/dev/null || cat /opt/chongou/tenant/start.sh 2>/dev/null || ls /etc/supervisor* 2>/dev/null || echo 'NO_START_SCRIPT'")
print("Start script:", out2)

out3, _ = run_cmd(client, "supervisorctl status 2>/dev/null || echo 'no supervisor'")
print("Supervisor:", out3)

print("\n" + "=" * 60)
print("2. 上传新 binary")
print("=" * 60)
local_file = r'e:\chongou\tenant-linux-new'
remote_file = '/opt/chongou/tenant/bin/tenant.new'

print(f"上传 {local_file} → {remote_file}")
sftp = client.open_sftp()
sftp.put(local_file, remote_file)

# 设置可执行权限
sftp.chmod(remote_file, stat.S_IRWXU | stat.S_IRGRP | stat.S_IXGRP | stat.S_IROTH | stat.S_IXOTH)
sftp.close()
print("上传完成，已设置执行权限")

# 验证文件大小
out4, _ = run_cmd(client, f"ls -lh {remote_file}")
print(out4)

print("\n" + "=" * 60)
print("3. 备份旧 binary，替换新 binary")
print("=" * 60)
out5, _ = run_cmd(client, "cp /opt/chongou/tenant/bin/tenant /opt/chongou/tenant/bin/tenant.bak.$(date +%Y%m%d%H%M%S) && echo 'backup ok'")
print(out5)

out6, _ = run_cmd(client, "mv /opt/chongou/tenant/bin/tenant.new /opt/chongou/tenant/bin/tenant && echo 'replace ok'")
print(out6)

print("\n" + "=" * 60)
print("4. 查找如何停止和启动 tenant-backend")
print("=" * 60)
# 查看宝塔面板是否有对应守护进程配置
out7, _ = run_cmd(client, "find /etc/supervisor* -name '*.conf' 2>/dev/null | head -10; ls /www/server/supervisor/conf* 2>/dev/null | head -10")
print("Supervisor configs:", out7)

# 宝塔 panel 的 pm2 方式
out8, _ = run_cmd(client, "which pm2 2>/dev/null && pm2 list 2>/dev/null || echo 'no pm2'")
print("PM2:", out8)

print("\n看进程怎么起来的 (查看 PID 文件和 cgroup)")
out9, _ = run_cmd(client, "cat /proc/$(pgrep -f /opt/chongou/tenant/bin/tenant)/status 2>/dev/null | head -5; cat /proc/$(pgrep -f /opt/chongou/tenant/bin/tenant)/cmdline 2>/dev/null | tr '\\0' ' '")
print(out9)

client.close()
