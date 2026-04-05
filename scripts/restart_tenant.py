import sys
sys.path.insert(0, 'scripts')
from server_conn import connect, run_cmd
import time

client = connect()

print("=" * 60)
print("1. 重启 chongou-tenant 服务")
print("=" * 60)
out1, err1 = run_cmd(client, "systemctl restart chongou-tenant && echo 'restart ok'")
print(out1)
if err1:
    print("STDERR:", err1)

time.sleep(3)

print("\n" + "=" * 60)
print("2. 检查服务状态")
print("=" * 60)
out2, _ = run_cmd(client, "systemctl status chongou-tenant --no-pager | head -25")
print(out2)

time.sleep(2)

print("\n" + "=" * 60)
print("3. 测试新版 API - operator/login")
print("=" * 60)
# 测试端口 8081
out3, _ = run_cmd(client, "curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8081/api/v1/public/operator/login")
print("Port 8081 GET status:", out3)

# POST 测试
out4, _ = run_cmd(client, """curl -s -X POST http://127.0.0.1:8081/api/v1/public/operator/login -H 'Content-Type: application/json' -d '{"username":"***REMOVED***","password":"***REMOVED***"}'""")
print("POST response (wrong pass):", out4)

# 测试端口 8080 作为对比
out5, _ = run_cmd(client, "curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8080/api/v1/public/operator/login")
print("Port 8080 status (admin backend):", out5)

print("\n" + "=" * 60)
print("4. 检查进程 PID 是否更新")
print("=" * 60)
out6, _ = run_cmd(client, "ps aux | grep chongou-tenant/bin/tenant | grep -v grep")
print(out6)

client.close()
