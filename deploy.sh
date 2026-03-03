minikube start
minikube stauts

minikube image build -t go-api:v1 .

# 创建一个名为 mysql-secret 的 Secret
kubectl create secret generic mysql-pass --from-literal=password='YourComplexPassword'
kubectl apply -f mysql-pvc.yaml
kubectl apply -f mysql-deployment.yaml
kubectl apply -f mysql-service.yaml

# 构建镜像
minikube image build -t go-api:v1 .
# 应用 K8s 配置
kubectl apply -f go-api.yaml
kubectl get pods
# 获取在 Windows 宿主机上访问的 URL
minikube service go-api-service --url
