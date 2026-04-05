import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()

# 给租户充值 9999 元预付费余额，同时确保 traffic_quota 足够
sql = """
UPDATE public.tenant_configs
SET prepaid_balance = 9999.00,
    traffic_quota = 10000.00,
    max_rooms = 10,
    max_products = 10000,
    max_members = 100000,
    updated_at = NOW()
WHERE tenant_id = 'bcf6cccd721f11e7b82161a3ff4fcee6';

SELECT tenant_id, prepaid_balance, traffic_quota, used_traffic, max_rooms FROM public.tenant_configs;
"""

cmd = f"""cat <<'EOSQL' | sudo -u postgres psql -d live_commerce
{sql}
EOSQL"""

out, err = run_cmd(client, cmd)
print(out)
if err and "could not change directory" not in err:
    print("ERR:", err)

client.close()
