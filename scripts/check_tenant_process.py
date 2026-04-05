"""
检查进程运行环境并重启 tenant-backend
"""
import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()

PID = None
out, _ = run_cmd(client, "pgrep -f '/opt/chongou/tenant/bin/tenant'")
if out.strip():
    PID = out.strip().split()[0]
    print(f"当前 PID: {PID}")
else:
    print("进程未运行")

if PID:
    # 获取进程工作目录
    out2, _ = run_cmd(client, f"ls -la /proc/{PID}/cwd 2>/dev/null")
    print("工作目录:", out2)
    
    # 获取环境变量（关键的几个）
    out3, _ = run_cmd(client, f"cat /proc/{PID}/environ 2>/dev/null | tr '\\0' '\\n' | grep -E 'DB|REDIS|JWT|PORT|CONFIG|TENANT|ENV|LOG' | head -30")
    print("关键环境变量:\n", out3)
    
    # 获取所有环境变量
    out4, _ = run_cmd(client, f"cat /proc/{PID}/environ 2>/dev/null | tr '\\0' '\\n' | head -50")
    print("\n所有环境变量(前50):\n", out4)
    
    # 获取 cmdline
    out5, _ = run_cmd(client, f"cat /proc/{PID}/cmdline 2>/dev/null | tr '\\0' ' '")
    print("\n命令行:", out5)
    
    # 查看 nohup.out 在哪里
    out6, _ = run_cmd(client, "find /opt/chongou/tenant/ -name '*.log' -o -name 'nohup*' 2>/dev/null | head -10")
    print("\n日志文件:", out6)
    
    # 查看 tenant 目录结构
    out7, _ = run_cmd(client, "ls -la /opt/chongou/tenant/")
    print("\n目录结构:", out7)
    
    # 查看有没有 .env 文件
    out8, _ = run_cmd(client, "cat /opt/chongou/tenant/.env 2>/dev/null | head -30 || cat /opt/chongou/tenant/config.yaml 2>/dev/null | head -30")
    print("\n配置文件:", out8)

client.close()
