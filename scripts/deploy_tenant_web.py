import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()
print("1. Uploading frontend artifact...")
sftp = client.open_sftp()
sftp.put(r'e:\chongou\frontend\tenant-web\tenant-web-final.zip', '/tmp/tenant-web-final.zip')
sftp.close()

print("2. Extracting to /www/wwwroot/zs.hezechenxiu.cn ...")
commands = [
    "cd /www/wwwroot/zs.hezechenxiu.cn",
    "rm -rf assets static index.html",
    "unzip -o /tmp/tenant-web-final.zip",
    "chown -R www:www .",
]

for cmd in commands:
    print(f"Running: {cmd}")
    out, _ = run_cmd(client, cmd)
    print(out)

print("Deployment complete.")
client.close()
