# PyJob Operator - Kubernetes 训练任务 Operator

一个用于管理深度学习训练任务的 Kubernetes Operator，支持 GPU 训练、分布式训练和持久化存储。
这个PyJob Operator项目是一个完整的、生产就绪的Kubernetes Operator实现，它不仅展示了Operator开发的最佳实践，还提供了丰富的示例和详细的文档。无论是学习Kubernetes Operator开发，还是作为实际项目的起点，都具有很高的价值。可以帮助SRE和运维开发工程师们在运维的海洋里尽情扩展定制。这也是我入手的第一个operator实现，给我带来了很大的启发，也是因为这个我学习了contorller和operator的区别以及理解有状态和无状态的区别，包括哪些适合daemonset，不需要早轮子，哪些是需要定制开发的场景，如果你也刚好接触operator可以一起交流，1300042631@qq.com。
这个operator的开发和2022年时二次开发openstack-nova组件还是不太一样的，不过都能学习到很多优秀的逻辑和思维以及异常处理，我认为思想非常重要，因为思想决定目标。哈哈😄

- CSDN博客: [从零开始构建Kubernetes Operator](https://mmwei.blog.csdn.net/article/details/151804974)
## 📖 目录

- [项目概述](#项目概述)
- [Controller vs Operator](#controller-vs-operator)
- [有状态服务 vs 无状态服务](#有状态服务-vs-无状态服务)
- [功能特性](#功能特性)
- [快速开始](#快速开始)
- [部署指南](#部署指南)
- [使用示例](#使用示例)
- [开发指南](#开发指南)
- [架构设计](#架构设计)
- [贡献指南](#贡献指南)

## 🎯 项目概述

PyJob Operator 是一个 Kubernetes Operator，专门用于管理深度学习训练任务。它简化了在 Kubernetes 集群中部署和管理训练任务的过程，支持 GPU 资源调度、分布式训练和持久化存储。

### 为什么需要 PyJob Operator？

在传统的 Kubernetes 环境中，部署训练任务需要手动创建多个资源：
- ConfigMap（存储训练脚本）
- PersistentVolumeClaim（存储数据和模型）
- Job（执行训练任务）
- Service（日志和监控）
- Ingress（访问入口）

PyJob Operator 将这些复杂的操作抽象为一个简单的自定义资源（CRD），让用户只需要定义一个 PyJob 资源就能自动完成整个训练任务的编排。

## 🔧 Controller vs Operator

### Controller（控制器）

Controller 是 Kubernetes 的核心概念，它负责维护集群中资源的期望状态：

- **工作原理**：持续监听资源变化，对比期望状态和实际状态，通过调和循环（Reconcile Loop）使实际状态向期望状态收敛
- **内置控制器**：Deployment Controller、StatefulSet Controller、Job Controller 等
- **职责**：管理单一类型资源的生命周期

```yaml
# Deployment Controller 示例
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx-deployment
spec:
  replicas: 3
  selector:
    matchLabels:
      app: nginx
  template:
    metadata:
      labels:
        app: nginx
    spec:
      containers:
      - name: nginx
        image: nginx:1.14.2
        ports:
        - containerPort: 80
```

### Operator（操作器）

Operator 是基于 Controller 模式的扩展，用于封装复杂应用的自动化运维逻辑：

- **工作原理**：定义自定义资源（CRD）+ 编写 Controller 来监听和处理这些资源
- **目标**：将有状态服务的运维知识编码到 Kubernetes 中
- **职责**：管理复杂应用的生命周期，包括备份、恢复、扩缩容、升级等

```yaml
# PyJob Operator 示例
apiVersion: training.example.com/v1
kind: PyJob
metadata:
  name: bert-training
spec:
  image: pytorch/pytorch:2.0
  command: ["python", "train.py"]
  gpu: 4
  datasetPath: "/mnt/data"
  outputPath: "/mnt/output"
```

### 核心区别

| 特性 | Controller | Operator |
|------|------------|----------|
| 管理对象 | 单一资源类型 | 复杂应用/有状态服务 |
| 运维逻辑 | 基础生命周期管理 | 复杂的业务逻辑 |
| 使用场景 | 无状态服务 | 有状态服务（数据库、消息队列、训练任务） |
| 开发复杂度 | 相对简单 | 较复杂，需要业务知识 |

## 🔄 有状态服务 vs 无状态服务

### 无状态服务（Stateless Service）

**定义**：服务本身不保存用户的会话/状态信息，每次请求都是独立的。

**特点**：
- 任意一个实例都能处理请求，没有依赖历史数据
- 扩缩容容易，加机器就是加副本，负载均衡即可
- 容器挂了重新起一个，用户几乎无感知

**典型例子**：
- Nginx、前端服务、很多微服务 API
- 请求 A 到 pod1，下一次请求 B 到 pod2，结果一致

**Kubernetes 管理**：
```yaml
# 使用 Deployment 管理无状态服务
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx
spec:
  replicas: 3
  selector:
    matchLabels:
      app: nginx
  template:
    spec:
      containers:
      - name: nginx
        image: nginx:1.20
```

### 有状态服务（Stateful Service）

**定义**：服务需要维护持久化数据或会话信息，实例之间不能随意替代。

**特点**：
- 实例之间不完全相同，通常有主从、副本、编号
- 重启/迁移时要考虑数据一致性、恢复机制
- 扩缩容需要额外逻辑，比如数据分片、复制、同步

**典型例子**：
- 数据库（MySQL、MongoDB、Postgres）
- 分布式存储（Ceph、HDFS）
- 消息队列（Kafka、RabbitMQ）
- 大模型训练时的 Parameter Server 或分布式 checkpoint

**Kubernetes 管理**：
```yaml
# 使用 StatefulSet 管理有状态服务
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: mysql
spec:
  serviceName: mysql
  replicas: 3
  selector:
    matchLabels:
      app: mysql
  template:
    spec:
      containers:
      - name: mysql
        image: mysql:8.0
        volumeMounts:
        - name: mysql-storage
          mountPath: /var/lib/mysql
  volumeClaimTemplates:
  - metadata:
      name: mysql-storage
    spec:
      accessModes: ["ReadWriteOnce"]
      resources:
        requests:
          storage: 10Gi
```

### Operator 在有状态服务中的价值

Operator 的最大价值就是给 Kubernetes "教会" 如何运维有状态服务和复杂业务逻辑：

- **MySQL Operator**：自动部署主从复制、故障转移
- **Kafka Operator**：管理 broker 扩缩容、Topic 生命周期
- **PyJob Operator**：管理训练任务生命周期、GPU 调度、模型存储

## ✨ 功能特性

- 🚀 **简化部署**：一个 YAML 文件定义整个训练任务
- 🎯 **GPU 支持**：自动调度 GPU 资源，支持多 GPU 训练
- 📊 **资源管理**：灵活的 CPU、内存、存储资源配置
- 🔄 **状态监控**：实时监控训练任务状态和进度
- 💾 **持久化存储**：支持数据集和模型输出的持久化
- 🔧 **故障恢复**：自动重试和错误处理机制
- 📈 **可扩展性**：支持分布式训练和集群扩缩容
- 🛡️ **安全性**：RBAC 权限控制和资源隔离

## 🚀 快速开始

### 前置要求

- Kubernetes 集群（v1.21+）
- kubectl 命令行工具
- Docker（用于构建镜像）
- Go 1.21+（用于开发）

### 安装步骤

1. **克隆项目**
```bash
git clone git@github.com:pwxwmm/k8s_operator_train.git
cd k8s_operator_train
```

2. **设置开发环境**
```bash
./scripts/dev-setup.sh
```

3. **构建 Operator**
```bash
# 设置镜像仓库（可选）
export REGISTRY="your-registry.com"
export VERSION="v1.0.0"

# 构建镜像
./scripts/build.sh

# 推送到仓库（可选）
export PUSH="true"
./scripts/build.sh
```

4. **部署到集群**
```bash
./scripts/deploy.sh
```

5. **验证安装**
```bash
kubectl get pyjobs -A
kubectl get pods -n system -l control-plane=controller-manager
```

## 📋 部署指南

### 生产环境部署

1. **配置镜像仓库**
```bash
export REGISTRY="your-production-registry.com"
export VERSION="v1.0.0"
```

2. **构建和推送镜像**
```bash
./scripts/build.sh
```

3. **部署到生产集群**
```bash
./scripts/deploy.sh
```

4. **配置 RBAC**
```bash
# 查看当前 RBAC 配置
kubectl get clusterrole pyjob-manager-role
kubectl get clusterrolebinding pyjob-manager-rolebinding
```

### 高可用部署

对于生产环境，建议启用 Leader Election：

```yaml
# config/manager/manager.yaml
spec:
  template:
    spec:
      containers:
      - name: manager
        args:
        - --leader-elect=true
        - --leader-elect-resource-name=pyjob.example.com
```

### 监控和日志

1. **启用 Prometheus 监控**
```bash
# 取消注释 config/default/kustomization.yaml 中的 Prometheus 配置
kubectl apply -f config/prometheus/
```

2. **查看日志**
```bash
kubectl logs -n system deployment/pyjob-controller-manager
```

## 💡 使用示例

### 基础训练任务

```yaml
apiVersion: training.example.com/v1
kind: PyJob
metadata:
  name: simple-training
spec:
  image: "pytorch/pytorch:2.0-cuda11.7-cudnn8-devel"
  command: 
    - "python"
    - "-c"
    - "print('Hello from PyJob!')"
  gpu: 1
  resources:
    cpu: "2"
    memory: "4Gi"
```

### 多 GPU 分布式训练

```yaml
apiVersion: training.example.com/v1
kind: PyJob
metadata:
  name: distributed-training
spec:
  image: "pytorch/pytorch:2.0-cuda11.7-cudnn8-devel"
  command:
    - "python"
    - "train_distributed.py"
    - "--world-size=4"
  gpu: 4
  resources:
    cpu: "8"
    memory: "16Gi"
  timeoutSeconds: 3600
```

### 带持久化存储的训练

```yaml
apiVersion: training.example.com/v1
kind: PyJob
metadata:
  name: training-with-storage
spec:
  image: "pytorch/pytorch:2.0-cuda11.7-cudnn8-devel"
  command:
    - "python"
    - "train.py"
    - "--data-dir=/mnt/dataset"
    - "--output-dir=/mnt/output"
  gpu: 2
  datasetPath: "/mnt/dataset"
  outputPath: "/mnt/output"
  resources:
    cpu: "4"
    memory: "8Gi"
    storage: "50Gi"
```

### 使用示例

```bash
# 创建训练任务
kubectl apply -f examples/simple-training.yaml

# 查看任务状态
kubectl get pyjobs
kubectl describe pyjob simple-training

# 查看任务日志
kubectl logs -l pyjob-name=simple-training

# 删除任务
kubectl delete pyjob simple-training
```

## 🛠️ 开发指南

### 项目结构

```
k8s_operator_train/
├── api/                    # API 定义
│   └── v1/                # v1 版本 API
│       ├── pyjob_types.go # PyJob 资源定义
│       └── groupversion_info.go
├── controllers/           # Controller 实现
│   └── pyjob_controller.go
├── config/               # 部署配置
│   ├── crd/             # CRD 定义
│   ├── rbac/            # RBAC 配置
│   ├── manager/         # Manager 部署
│   └── default/         # Kustomize 配置
├── examples/            # 使用示例
├── scripts/            # 构建脚本
├── main.go            # 程序入口
├── Makefile           # 构建配置
└── Dockerfile         # 镜像构建
```

### 开发环境设置

1. **安装依赖**
```bash
go mod tidy
```

2. **生成代码**
```bash
make generate
make manifests
```

3. **本地运行**
```bash
make run
```

4. **运行测试**
```bash
make test
```

### 添加新功能

1. **修改 API 定义**
```go
// api/v1/pyjob_types.go
type PyJobSpec struct {
    // 添加新字段
    NewField string `json:"newField,omitempty"`
}
```

2. **更新 Controller 逻辑**
```go
// controllers/pyjob_controller.go
func (r *PyJobReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    // 添加新逻辑
}
```

3. **重新生成代码**
```bash
make generate
make manifests
```

### 调试技巧

1. **本地调试**
```bash
# 使用 kubectl proxy 访问集群
kubectl proxy --port=8080

# 设置环境变量
export KUBECONFIG=/path/to/kubeconfig
```

2. **查看事件**
```bash
kubectl get events --sort-by=.metadata.creationTimestamp
```

3. **查看资源状态**
```bash
kubectl describe pyjob <name>
kubectl get pyjob <name> -o yaml
```

## 🏗️ 架构设计

### 整体架构

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   PyJob CRD     │───▶│  PyJob Controller│───▶│  Kubernetes Job │
└─────────────────┘    └──────────────────┘    └─────────────────┘
         │                        │                        │
         ▼                        ▼                        ▼
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   User Input    │    │  Reconcile Loop  │    │   Pod Creation  │
└─────────────────┘    └──────────────────┘    └─────────────────┘
```

### 核心组件

1. **PyJob CRD**：自定义资源定义，描述训练任务的期望状态
2. **PyJob Controller**：控制器，负责调和实际状态和期望状态
3. **Kubernetes Job**：底层 Kubernetes 资源，实际执行训练任务
4. **PersistentVolumeClaim**：持久化存储，存储数据和模型

### 工作流程

1. **用户创建 PyJob**：用户通过 kubectl 或 YAML 文件创建 PyJob 资源
2. **Controller 监听**：PyJob Controller 监听到资源创建事件
3. **状态调和**：Controller 执行 Reconcile 逻辑，创建必要的 Kubernetes 资源
4. **任务执行**：Kubernetes Job 创建 Pod 执行训练任务
5. **状态更新**：Controller 持续监控任务状态，更新 PyJob 状态

### 扩展点

- **Webhook**：可以添加验证和变更 webhook 来增强 API
- **Metrics**：集成 Prometheus 监控指标
- **Events**：发送 Kubernetes 事件用于监控和告警
- **Finalizers**：实现优雅的资源清理

## 🤝 贡献指南

我们欢迎任何形式的贡献！

### 贡献方式

1. **报告问题**：在 GitHub Issues 中报告 bug 或提出功能请求
2. **提交代码**：Fork 项目，创建分支，提交 Pull Request
3. **改进文档**：完善 README、添加示例、修正错误
4. **分享经验**：分享使用经验和最佳实践

### 开发流程

1. **Fork 项目**
```bash
git clone https://github.com/your-username/k8s_operator_train.git
cd k8s_operator_train
```

2. **创建分支**
```bash
git checkout -b feature/your-feature-name
```

3. **开发功能**
```bash
# 修改代码
# 运行测试
make test

# 生成代码
make generate
make manifests
```

4. **提交代码**
```bash
git add .
git commit -m "Add your feature"
git push origin feature/your-feature-name
```

5. **创建 Pull Request**
在 GitHub 上创建 Pull Request，描述你的更改

### 代码规范

- 遵循 Go 官方代码规范
- 添加必要的注释和文档
- 编写单元测试
- 确保所有测试通过

## 📄 许可证

本项目采用 Apache 2.0 许可证。详情请参见 [LICENSE](LICENSE) 文件。

## 🙏 致谢

感谢以下开源项目：
- [Kubebuilder](https://kubebuilder.io/) - Kubernetes Operator 开发框架
- [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime) - Kubernetes Controller 运行时
- [Kubernetes](https://kubernetes.io/) - 容器编排平台

## 📞 联系我们

- GitHub Issues: [项目 Issues](https://github.com/pwxwmm/k8s_operator_train/issues)
- CSDN博客: [从零开始构建Kubernetes Operator](https://mmwei.blog.csdn.net/article/details/151804974)
- 邮箱: 1300042631@qq.com / mmwei3@iflytek.com
- 作者: mmwei3
- 创建日期: 2025-08-16

---

**开始你的 Kubernetes Operator 开发之旅！** 🚀
