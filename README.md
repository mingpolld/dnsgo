# GoDNS Kubernetes (K8s) 部署指南

本目录 (`/opt/app/godns1`) 已完成 K8s 容器化改造：
- **单容器前后端一体 (`godns-app`)**：基于 `amazonlinux:2023`，运行内嵌前端静态资源的单一 Go 二进制 `/app/dns`，直接监听 `8080` 端口；
- **SQLite 持久化存储**：数据库文件 `/app/databases/godns.db` 与定时 Excel 备份 `/app/databases/backups` 统一挂载至 PVC `godns-data-pvc`（`ReadWriteOnce` + `Recreate` 发布策略）；
- **优雅停机与探针**：内置 `/health`（存活探针）、`/readyz`（就绪探针，校验数据库连接）及 `SIGTERM` 优雅停机（自动排空 HTTP 请求、停止 Cron 并刷盘 SQLite WAL）；
- **无头浏览器独立服务 (`flaresolverr`)**：通过 K8s ClusterIP Service `http://flaresolverr:8191/v1` 调用，`/tmp` 使用 `emptyDir (Memory, 256Mi)`。

---

## 1. 构建并推送镜像

```bash
cd /opt/app/godns1

# 构建镜像（示例：推送至 AWS ECR 或私有镜像仓库）
docker build -t <registry>/godns:latest .
docker push <registry>/godns:latest
```

---

## 2. 按需修改 K8s 清单

在部署前修改以下文件：
1. `k8s/godns-app.yaml`：将 `image: godns:latest` 替换为你的仓库镜像地址；
2. `k8s/secret.yaml`：替换 `JWT_SECRET`（如启用 SSO，同时填入 `SSO_CLIENT_ID` 与 `SSO_CLIENT_SECRET`）；
3. `k8s/configmap.yaml`：按需启用并配置 `SSO_*` 参数；
4. `k8s/pvc.yaml`：按集群情况指定 `storageClassName`（如 AWS EKS 的 `gp3`）；
5. `k8s/ingress.yaml`：修改域名 `godns.example.com` 并启用对应 Ingress 控制器（AWS ALB 或 Ingress-NGINX）注解。

---

## 3. 一键部署

```bash
kubectl apply -k /opt/app/godns1/k8s
```

查看运行状态：

```bash
kubectl get pods,svc,pvc,ingress -n godns
kubectl logs -f deploy/godns-app -n godns
```

---

## 4. 导入现有 SQLite 数据（可选）

如果需要将宿主机现有的 `godns.db` 迁入 K8s PVC：

```bash
# 1. 等待 godns-app Pod 就绪后获取 Pod 名称
POD=$(kubectl get pod -n godns -l app=godns-app -o jsonpath='{.items[0].metadata.name}')

# 2. 先拷贝数据库文件到 PVC 临时文件，再通过重启干净切换
kubectl cp /opt/app/godns/databases/godns.db godns/${POD}:/app/databases/godns.db.incoming
kubectl exec -n godns ${POD} -- sh -c "rm -f /app/databases/godns.db-wal /app/databases/godns.db-shm && mv /app/databases/godns.db.incoming /app/databases/godns.db"

# 3. 触发 Recreate 重启使新数据库生效
kubectl rollout restart deployment/godns-app -n godns
kubectl rollout status deployment/godns-app -n godns
```

> 建议导入时确保 `godns.db` 在拷贝前处于静默/已 checkpoint 状态（避免漏拷贝 `-wal` 文件）。
