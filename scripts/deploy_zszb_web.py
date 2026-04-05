import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()

# Upload to zszb site
print("1. Uploading frontend to zszb.hezechenxiu.cn...")
sftp = client.open_sftp()
sftp.put(r'e:\chongou\frontend\tenant-web\tenant-web-final.zip', '/tmp/tenant-web-zszb.zip')
sftp.close()

print("2. Backing up and extracting...")
cmds = [
    "cd /www/wwwroot/zszb.hezechenxiu.cn && rm -rf assets index.html",
    "cd /www/wwwroot/zszb.hezechenxiu.cn && unzip -o /tmp/tenant-web-zszb.zip",
    "chown -R www:www /www/wwwroot/zszb.hezechenxiu.cn",
    "ls -la /www/wwwroot/zszb.hezechenxiu.cn/",
    "ls /www/wwwroot/zszb.hezechenxiu.cn/assets/PaymentConfig* 2>/dev/null",
    "ls /www/wwwroot/zszb.hezechenxiu.cn/assets/MiniProgramConfig* 2>/dev/null",
]

for cmd in cmds:
    print(f"Running: {cmd}")
    out, _ = run_cmd(client, cmd)
    print(out)

print("\nDeployment to zszb complete!")
client.close()
