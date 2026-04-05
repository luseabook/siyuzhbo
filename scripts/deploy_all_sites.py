import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()
sftp = client.open_sftp()

print("1. Uploading frontend zip...")
sftp.put(r'e:\chongou\frontend\tenant-web\tenant-web-final.zip', '/tmp/tenant-web-v2.zip')
sftp.close()

sites = [
    '/www/wwwroot/zs.hezechenxiu.cn',
    '/www/wwwroot/zszb.hezechenxiu.cn',
]

for site in sites:
    print(f"\n2. Deploying to {site}...")
    cmds = [
        f"cd {site} && rm -rf assets index.html",
        f"cd {site} && unzip -o /tmp/tenant-web-v2.zip",
        f"chown -R www:www {site}",
    ]
    for cmd in cmds:
        out, _ = run_cmd(client, cmd)

    # Verify
    out, _ = run_cmd(client, f"ls {site}/assets/MiniProgramConfig* 2>/dev/null")
    print(f"  MiniProgramConfig files: {out.strip()}")

print("\nAll sites deployed!")
client.close()
