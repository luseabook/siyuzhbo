"""执行 048 迁移脚本到生产服务器"""
import paramiko
import sys
import time

SERVER = {"host": "43.248.133.150", "port": 22, "user": "root", "password": "***REMOVED***"}
DB_NAME = "live_commerce"

def main():
    # 读取迁移文件
    sql_file = "tenant-backend/migrations/048_fix_room_products_and_robots.sql"
    with open(sql_file, "r", encoding="utf-8") as f:
        sql = f.read()

    print(f"Migration file: {sql_file} ({len(sql)} bytes)")

    # SSH 连接
    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    print(f"Connecting to {SERVER['host']}...")
    client.connect(
        SERVER["host"],
        port=SERVER["port"],
        username=SERVER["user"],
        password=SERVER["password"],
        timeout=15,
        banner_timeout=15,
        auth_timeout=15,
        look_for_keys=False,
        allow_agent=False,
    )
    print("Connected!")

    # 上传迁移文件
    sftp = client.open_sftp()
    remote_path = "/tmp/048_fix_room_products_and_robots.sql"
    with sftp.open(remote_path, "w") as f:
        f.write(sql)
    sftp.close()
    print(f"Uploaded to {remote_path}")

    # 执行迁移
    cmd = f"sudo -u postgres psql -d {DB_NAME} -v ON_ERROR_STOP=0 -f {remote_path}"
    print(f"Running: {cmd}")
    _, stdout, stderr = client.exec_command(cmd, timeout=60)

    out = stdout.read().decode("utf-8", errors="replace")
    err = stderr.read().decode("utf-8", errors="replace")

    if out:
        print("=== Output ===")
        print(out)
    if err:
        print("=== Errors ===")
        print(err)

    # 清理
    client.exec_command(f"rm -f {remote_path}")
    client.close()
    print("Done!")

if __name__ == "__main__":
    main()
