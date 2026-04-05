"""
端到端测试：
1. Operator 登录 → 获取 JWT token
2. 用 token 查询直播间
3. 用 token 获取推流地址
"""
import sys
import json
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd

client = connect()
BASE = "http://127.0.0.1:8081"

print("=" * 60)
print("1. Operator 登录测试 (***REMOVED***/***REMOVED***)")
print("=" * 60)
# 用 8081 端口 (tenant backend)
out1, _ = run_cmd(client, f"""curl -s -X POST {BASE}/api/v1/public/operator/login \
  -H 'Content-Type: application/json' \
  -d '{{"username":"***REMOVED***","password":"***REMOVED***"}}'""")
print("Login response:", out1)

try:
    resp = json.loads(out1)
    token = resp.get('token')
    if token:
        print(f"\n✅ 登录成功，token: {token[:40]}...")
        
        print("\n" + "=" * 60)
        print("2. 获取直播间列表")
        print("=" * 60)
        out2, _ = run_cmd(client, f"""curl -s -X GET {BASE}/api/v1/operator/rooms \
          -H 'Authorization: Bearer {token}'""")
        print("Rooms:", out2[:500])
        
        rooms_resp = json.loads(out2)
        rooms = rooms_resp.get('data', rooms_resp.get('list', rooms_resp.get('rooms', [])))
        room_id = None
        if isinstance(rooms, list) and rooms:
            room_id = rooms[0].get('id')
        elif isinstance(rooms_resp, dict) and 'data' in rooms_resp:
            data = rooms_resp['data']
            if isinstance(data, list) and data:
                room_id = data[0].get('id')
        
        if room_id:
            print(f"\n找到直播间 ID: {room_id}")
            
            print("\n" + "=" * 60)
            print("3. 获取推流地址 (push URL)")
            print("=" * 60)
            out3, _ = run_cmd(client, f"""curl -s -X GET {BASE}/api/v1/operator/rooms/{room_id}/push-url \
              -H 'Authorization: Bearer {token}'""")
            print("Push URL response:", out3)
        else:
            print("\n没有找到直播间 ID (rooms response 结构未知)")
            print("Full rooms response:", out2[:1000])
    else:
        print(f"\n❌ 登录失败: {resp}")
except Exception as e:
    print(f"Error parsing response: {e}")
    print("Raw response:", out1)

client.close()
