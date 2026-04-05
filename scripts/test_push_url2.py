import sys, json
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()
BASE = 'http://127.0.0.1:8081'
ROOM_ID = 'bc9e9879-39cc-4d82-bd4a-bc8d418891f0'

# 先重新登录获取新 token
out0, _ = run_cmd(client, f"curl -s -X POST {BASE}/api/v1/public/operator/login -H 'Content-Type: application/json' -d '{{\"username\":\"***REMOVED***\",\"password\":\"***REMOVED***\"}}'")
resp0 = json.loads(out0)
TOKEN = resp0['token']
print(f"Token: {TOKEN[:40]}...")

# POST push-url (request new push URL)
print("\n--- POST push-url ---")
cmd = f"curl -s -X POST {BASE}/api/v1/operator/rooms/{ROOM_ID}/push-url -H 'Authorization: Bearer {TOKEN}' -H 'Content-Type: application/json' -d '{{}}'"
out1, _ = run_cmd(client, cmd)
print("Response:", out1)

# 如果成功，解析推流地址返回
try:
    r = json.loads(out1)
    if 'push_url' in r or 'url' in r or 'data' in r:
        print("\n✅ 成功获取推流地址！")
    elif 'message' in r:
        print(f"\n❌ 错误: {r['message']}")
except:
    print("无法解析响应")

client.close()
