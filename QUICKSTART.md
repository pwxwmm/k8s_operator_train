# PyJob Operator 快速开始指南

## 🚀 5分钟快速体验

### 1. 环境准备

确保你的环境满足以下要求：
- Kubernetes 集群（v1.21+）
- kubectl 命令行工具
- Docker（可选，用于构建镜像）

### 2. 部署 Operator

```bash
# 克隆项目
git clone git@github.com:pwxwmm/k8s_operator_train.git
cd k8s_operator_train

# 设置开发环境
./scripts/dev-setup.sh

# 构建和部署
./scripts/build.sh
./scripts/deploy.sh
```

### 3. 运行第一个训练任务

```bash
# 创建简单的训练任务
kubectl apply -f examples/simple-training.yaml

# 查看任务状态
kubectl get pyjobs
kubectl get jobs
kubectl get pods

# 查看任务日志
kubectl logs -l pyjob-name=simple-training

# 清理任务
kubectl delete pyjob simple-training
```

### 4. 运行 GPU 训练任务

```bash
# 创建多 GPU 训练任务
kubectl apply -f examples/multi-gpu-training.yaml

# 监控训练进度
kubectl get pyjob multi-gpu-training -w

# 清理任务
kubectl delete pyjob multi-gpu-training
```

### 5. 运行带存储的训练任务

```bash
# 创建带持久化存储的训练任务
kubectl apply -f examples/training-with-pvc.yaml

# 查看存储状态
kubectl get pvc
kubectl get pv

# 清理任务和存储
kubectl delete pyjob training-with-storage
kubectl delete pvc dataset-pvc output-pvc
```

## 📊 常用命令

```bash
# 查看所有 PyJob 资源
kubectl get pyjobs -A

# 查看 PyJob 详细信息
kubectl describe pyjob <name>

# 查看 PyJob 的 YAML 定义
kubectl get pyjob <name> -o yaml

# 查看 Operator 状态
kubectl get pods -n system -l control-plane=controller-manager

# 查看 Operator 日志
kubectl logs -n system deployment/pyjob-controller-manager

# 删除 Operator
./scripts/undeploy.sh
```

## 🔧 自定义训练任务

创建你自己的训练任务：

```yaml
apiVersion: training.example.com/v1
kind: PyJob
metadata:
  name: my-training
spec:
  image: "your-image:tag"
  command: ["python", "train.py"]
  gpu: 2
  resources:
    cpu: "4"
    memory: "8Gi"
```

## 🆘 故障排除

### 常见问题

1. **Operator 无法启动**
```bash
kubectl describe pod -n system -l control-plane=controller-manager
kubectl logs -n system deployment/pyjob-controller-manager
```

2. **PyJob 状态一直 Pending**
```bash
kubectl describe pyjob <name>
kubectl get events --sort-by=.metadata.creationTimestamp
```

3. **GPU 资源不足**
```bash
kubectl describe nodes
kubectl get nodes -o json | jq '.items[].status.allocatable | {nvidia.com/gpu}'
```

### 获取帮助

- 查看详细文档：[README.md](README.md)
- 技术博客：[CSDN博客 - 从零开始构建Kubernetes Operator](https://mmwei.blog.csdn.net/article/details/151804974)
- 提交问题：[GitHub Issues](https://github.com/pwxwmm/k8s_operator_train/issues)
- 联系作者：1300042631@qq.com / mmwei3@iflytek.com

---

**开始你的 Kubernetes Operator 开发之旅！** 🎉
