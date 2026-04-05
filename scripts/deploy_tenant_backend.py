import sys
import os
import stat
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()
sftp = client.open_sftp()
local_file = r'e:\chongou\tenant-backend\tenant-backend-linux'
remote_file = '/opt/chongou/tenant/bin/tenant.new'

print("1. Uploading backend binary...")
sftp.put(local_file, remote_file)
sftp.chmod(remote_file, stat.S_IRWXU | stat.S_IRGRP | stat.S_IXGRP | stat.S_IROTH | stat.S_IXOTH)
sftp.close()

print("2. Replacing and restarting...")
cmds = [
    "cp /opt/chongou/tenant/bin/tenant /opt/chongou/tenant/bin/tenant.bak.$(date +%Y%m%d%H%M%S)",
    "mv /opt/chongou/tenant/bin/tenant.new /opt/chongou/tenant/bin/tenant",
    "supervisorctl restart tenant"
]

for cmd in cmds:
    print(f"Running: {cmd}")
    out, _ = run_cmd(client, cmd)
    print(out)

print("Backend deployment complete.")
client.close()
