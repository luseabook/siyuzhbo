import sys
import time
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()

# Fix config - remove duplicated/broken encryption_key lines, add clean one
print("1. Fixing config file...")
cmds = [
    # Remove all encryption_key lines (both broken and good)
    "sed -i '/encryption_key/d' /opt/chongou/tenant/config/config.yaml",
    # Remove trailing blank lines
    "sed -i -e :a -e '/^\\n*$/{$d;N;ba' -e '}' /opt/chongou/tenant/config/config.yaml",
    # Add clean encryption_key
    "echo '' >> /opt/chongou/tenant/config/config.yaml",
    "echo 'encryption_key: e0adbd827f940d90d0a66b8ef42273e3b1512eda4a4c3f7a39b9c297f4b91beb' >> /opt/chongou/tenant/config/config.yaml",
]
for cmd in cmds:
    out, _ = run_cmd(client, cmd)
    if out.strip():
        print(out)

# Show final config
print("\n2. Final config tail:")
out, _ = run_cmd(client, "tail -8 /opt/chongou/tenant/config/config.yaml")
print(out)

# Restart
print("3. Restarting backend...")
out, _ = run_cmd(client, "systemctl restart chongou-tenant")
print("Restart commanded, waiting 5s...")
time.sleep(5)

# Check
print("4. Status:")
out, _ = run_cmd(client, "systemctl is-active chongou-tenant")
print(f"  Service: {out.strip()}")

# Test APIs
print("5. Testing APIs:")
out, _ = run_cmd(client, "curl -s -o /dev/null -w '%{http_code}' -H 'X-Tenant-ID: bcf6cccd721f11e7b82161a3ff4fcee6' http://127.0.0.1:8081/api/v1/operator/payment/merchants")
print(f"  /payment/merchants: {out.strip()}")

out, _ = run_cmd(client, "curl -s -o /dev/null -w '%{http_code}' -H 'X-Tenant-ID: bcf6cccd721f11e7b82161a3ff4fcee6' http://127.0.0.1:8081/api/v1/operator/payment/huifu_merchants")
print(f"  /payment/huifu_merchants: {out.strip()}")

out, _ = run_cmd(client, "curl -s -o /dev/null -w '%{http_code}' -H 'X-Tenant-ID: bcf6cccd721f11e7b82161a3ff4fcee6' http://127.0.0.1:8081/api/v1/operator/payment/router/config")
print(f"  /payment/router/config: {out.strip()}")

# Check logs for errors
print("\n6. Recent logs:")
out, _ = run_cmd(client, "journalctl -u chongou-tenant --no-pager -n 10 --output=cat")
print(out)

client.close()
print("\nDone!")
