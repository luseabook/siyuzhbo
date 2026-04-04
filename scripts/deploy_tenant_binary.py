"""上传新的 tenant binary 到服务器并重启服务"""
import paramiko
import os
import time

SERVER = {"host": "43.248.133.150", "port": 22, "user": "root", "password": "***REMOVED***"}
LOCAL_BIN = "tenant-linux-new"
REMOTE_BIN = "/opt/chongou/tenant/bin/tenant"
SERVICE = "chongou-tenant"

def run(client, cmd, timeout=30):
    _, stdout, stderr = client.exec_command(cmd, timeout=timeout)
    out = stdout.read().decode("utf-8", errors="replace")
    err = stderr.read().decode("utf-8", errors="replace")
    return out, err

def main():
    file_size = os.path.getsize(LOCAL_BIN)
    print(f"Binary: {LOCAL_BIN} ({file_size/1024/1024:.1f} MB)")

    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    client.connect(SERVER["host"], port=22, username=SERVER["user"], password=SERVER["password"],
                   timeout=30, look_for_keys=False, allow_agent=False)
    print(f"Connected to {SERVER['host']}")

    # 上传二进制
    print("Uploading binary...")
    sftp = client.open_sftp()
    sftp.put(LOCAL_BIN, REMOTE_BIN + ".new")
    sftp.close()
    print("Uploaded!")

    # 备份旧版本
    out, err = run(client, f"cp {REMOTE_BIN} {REMOTE_BIN}.bak 2>/dev/null; echo 'backup done'")
    print(f"Backup: {out.strip()}")

    # 替换二进制
    out, err = run(client, f"mv {REMOTE_BIN}.new {REMOTE_BIN} && chmod +x {REMOTE_BIN} && echo 'replaced'")
    print(f"Replace: {out.strip()}")
    if err: print(f"ERR: {err.strip()}")

    # 重启服务
    print(f"Restarting {SERVICE}...")
    out, err = run(client, f"systemctl restart {SERVICE} && echo 'restarted'", timeout=30)
    print(f"Restart: {out.strip()}")
    if err: print(f"ERR: {err.strip()}")

    # 等待启动
    time.sleep(3)

    # 检查服务状态
    out, err = run(client, f"systemctl is-active {SERVICE}")
    status = out.strip()
    print(f"Service status: {status}")

    # 查看最新日志
    out, err = run(client, f"journalctl -u {SERVICE} --no-pager -n 15 2>/dev/null")
    print(f"\n=== Last 15 log lines ===\n{out}")

    client.close()
    print("\nDone!")

if __name__ == "__main__":
    main()
