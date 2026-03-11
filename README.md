go mod init go-mysql-api
go get -u github.com/gin-gonic/gin
go get -u github.com/go-sql-driver/mysql

创建密码（Secret）,使用 Secret 对象,避免硬编码
在 Kubernetes 中，Secret 是一种专门用来存储敏感信息（如密码、Token、密钥）的对象。
做法：通过 kubectl 创建 Secret，密码会被加密存储在集群的 etcd 数据库中。
引用：YAML 文件里只写“我要引用名为 mysql-pass 的密码”，不出现明文。

# 查看 Secret 列表
kubectl get secrets

# 查看具体内容
kubectl get secret mysql-pass -o yaml

# 会自动在虚拟机的 /tmp 或 /var 目录下创建一个文件夹
kubectl get pvc


kubectl apply -f mysql-pvc.yaml
kubectl apply -f mysql-deployment.yaml
kubectl apply -f mysql-service.yaml
kubectl get pods -w
kubectl logs -f <name>
# 查看详细“诊断报告”
kubectl describe pod <name>

kubectl exec -it <name> -- mysql -u root -p'YourComplexPassword' -e "show databases;"
# 持久化卷 (PVC) 冲突
kubectl delete deployment mysql
kubectl delete pvc mysql-pv-claim
# 重新应用
kubectl apply -f mysql-pvc.yaml
kubectl apply -f mysql-deployment.yaml

# 1. 先进入容器
kubectl exec -it mysql-57bc7bfc76-vg6ss -- bash
# 2. 在容器内部执行（手动输入密码）
mysql -u root -p
# 然后手动输入 YourComplexPassword

```sql
-- 1. 创建业务数据库
CREATE DATABASE IF NOT EXISTS testdb;
-- 2. 创建应用专用用户（仅允许集群内网段或全网，但权限受限）
-- 虽然 host 还是 '%'，但它只能操作 testdb，拿不到系统权限
CREATE USER 'go_app_user'@'%' IDENTIFIED BY 'AppSpecificPassword';
-- 3. 授予最小权限（仅 DML，不给 DROP/GRANT 等 DDL 权限）
GRANT SELECT, INSERT, UPDATE, DELETE, CREATE ON testdb.* TO 'go_app_user'@'%';
FLUSH PRIVILEGES;
```

#宿主机电脑（如 Navicat）连接，可以运行：
#minikube service mysql --url

# 指向 Minikube 的 Docker 环境
# 不使用宿主机上面的docker的镜像，build的时候需要指定到minikube的镜像里
minikube docker-env 本身会输出一串控制台指令：
powershell
$env:DOCKER_TLS_VERIFY = "1"
$env:DOCKER_HOST = "tcp://127.0.0.1:59123"
$env:DOCKER_CERT_PATH = "C:\Users\Admin\.minikube\certs"
$env:MINIKUBE_ACTIVE_DOCKERD = "minikube"

eval $(minikube docker-env)	
minikube docker-env | Invoke-Expression

minikube image build -t go-api:v1 .

# 替换为你的 Pod 真实全名
kubectl delete pod <name>

# 查看所有 Deployment
kubectl get deployments

# 查看所有 Service
kubectl get services

# 查看所有 Pod（确认那个报错的 Pod 是否还在）
kubectl get pods

失败的话的处理
# 方案 A：通过文件删除（最推荐）
kubectl delete -f go-api.yaml

# 方案 B：按名称删除 Deployment
kubectl delete deployment go-api


curl -X POST http://<URL>/api/users \
     -H "Content-Type: application/json" \
     -d '{"username": "new_tester"}'

GET http://<URL>/api/users

# 仪表盘
minikube dashboard

### 在 Gin 中增加 /metrics 接口最标准、最快捷的方法是使用官方推荐的 prometheus-gin 中间件。它能自动收集 HTTP 请求数、延迟、响应码等核心指标。
启动程序后访问 http://localhost:8080/metrics，你会看到大量符合 Prometheus 标准格式 的文本，例如：
gin_http_requests_total: 总请求量（按方法、路径、状态码分类）。
gin_http_request_duration_seconds: 请求耗时分布（用于计算 P99 延迟）。
go_memstats_alloc_bytes: 当前 Go 程序的内存占用情况（标准库自带）。
在 Kubernetes 环境中，这通常配合 Prometheus Operator 使用。你需要在 K8s 中配置 ServiceMonitor 或者在 Pod 的 YAML 中添加以下 Annotations，让 Prometheus 自动发现你的接口：
metadata:
  name: go-api
  annotations:
    prometheus.io/scrape: "true"   # 告诉 Prometheus 爬取这个 Pod
    prometheus.io/path: "/metrics" # 爬取的路径
    prometheus.io/port: "8080"    # 爬取的端口