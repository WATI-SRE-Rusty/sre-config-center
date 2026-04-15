# WATI Config Center 设计文档

> **版本**: v3.0 | **日期**: 2026-04-15 | **状态**: Draft

---

## 1. 概述

### 1.1 问题

WATI 业务服务配置分散在 5 种来源中，缺乏统一视图、变更追溯和集中备份。

| 平台 | 配置源 | 说明 |
|------|--------|------|
| GKE | Helm Values → ConfigMap | helmcharts 仓库 values YAML |
| GKE | K8s Secret | 手动管理的集群 Secret |
| GKE | Filestore NFS | 服务挂载的 NFS 配置文件 |
| Cloud Run | Terragrunt Config | terragrunt-services 仓库 JSON（envs + secret_key_ref） |
| Cloud Run | GCP Secret Manager | Terragrunt 通过 secret_key_ref 引用的实际值 |

**规模**：GKE ~60 业务服务 + Cloud Run ~55 业务服务。基础设施组件（datadog、elasticsearch、ingress-nginx 等）不纳入管理。

### 1.2 目标

Config Center 是**配置管理中间层**（不替代原有配置源）：

- **统一查看**：一个界面浏览所有服务配置
- **代理更新**：所有写入先落 `change_request`，按 `Service + Environment` 串行执行
- **冲突收敛**：基于 expected revision 做乐观并发控制，冲突显式失败而不是覆盖写入
- **集中备份**：每次变更自动备份 + 每日全量快照
- **审计追踪**：所有操作留痕，DB 不存配置值
- **漂移自愈**：持续检测 desired / observed 差异，低风险场景自动 reconcile

---

## 2. 核心模型

### 2.1 Service + Environment

所有配置以 **Service x Environment** 组织。

| 维度 | 说明 | 示例 |
|------|------|------|
| Service | 可部署服务或单体 chart | `wati-mt-latest`, `astra-voice-service`, `cloud-api-waba-webhook` |
| Environment | 部署目标（从文件名自动提取） | `mt-prod`, `eu-prod`, `mt-dev-analytics`, `prod` |

### 2.2 Source vs Item

| 层级 | 说明 | 操作 |
|------|------|------|
| **Source（配置源）** | 一个配置文件或资源集合（如 YAML/JSON 文件、K8s Secret 资源） | **仅导入**（拉取解析并注册，不创建/删除配置源文件本身） |
| **Item（配置项）** | 配置源中的单个 key-value | **增删改查**（在已导入的配置源上操作） |

### 2.3 平台配置模式对比

两个平台遵循相同的**明文/密钥分离**模式：

| | GKE 服务 | Cloud Run 服务 |
|---|---------|---------------|
| 明文配置存储 | Helm values `configMap.data.env` | Terragrunt `envs[]` |
| 密钥声明 | Helm `secret.name`（仅名称） | Terragrunt `envs_secret{}.secret_key_ref` |
| 密钥实际值 | K8s Secret | GCP Secret Manager |
| 明文修改方式 | commit values YAML | commit terragrunt JSON |
| 密钥值修改方式 | K8s API patch | SM AddSecretVersion |
| 明文管理 Connector | HelmValuesConnector | TerragruntConfigConnector |
| 密钥管理 Connector | KubeSecretConnector | SecretManagerConnector |

### 2.4 Source Version Control

有，但需要明确区分两层：

- **源系统原生版本**：Git commit、K8s `resourceVersion`、Secret Manager version、NFS 文件 checksum
- **Config Center 统一版本账本**：按 `source` 维度追加 `source_version`，用于审计、diff、恢复和漂移收敛

`version control` 按数据源建模，不按单个配置项建模。一个数据源对应一条连续版本链，配置项变更只是该版本链上的一次修订。

| 数据源 | Version Key | 说明 | 恢复语义 |
|--------|-------------|------|----------|
| Helm values / Terragrunt JSON | Git `commit_sha` + file path + blob SHA | 直接复用 Git 原生版本历史 | 恢复到某个 commit 或生成 revert commit |
| K8s Secret | `source_version_id` + `resourceVersion` + value checksum | `resourceVersion` 只用于并发控制；历史版本由 Config Center 快照维护 | 通过快照内容重新 patch Secret |
| Secret Manager | `secret_name` + GCP `version_number` | GCP 有原生 version，Config Center 额外记录引用变更和审批链 | 将引用切回旧 version 或创建新 version 承载旧值 |
| Filestore NFS | `source_version_id` + file checksum + mtime | NFS 无原生版本，需要 Config Center 自建版本链 | 从快照恢复文件并原子 rename |

统一规则：

- 每次成功写入都要生成一个新的 `source_version`
- 一个 `source` 只有一个 `current_version_id`
- `change_request` 记录的是“谁触发了变更”，`source_version` 记录的是“变更后源数据处于哪个版本”
- `drift_record` 必须同时关联 `desired_version_id` 和 `observed_version_hint`

### 2.5 Rollback Model

回滚不是“直接把数据库里的指针改回去”，而是**基于历史版本生成一个新的 restore change_request**。

| 场景 | 回滚动作 | 结果 |
|------|----------|------|
| Git 配置源 | 基于目标版本生成 revert commit 或按旧内容生成新 commit | Git 历史连续，便于审计 |
| K8s Secret | 从目标 `source_version` 解密并重新 patch | 产生新的 Secret 内容版本 |
| Secret Manager | 默认创建一个承载旧值的新 version，并把引用切到新 version | 避免依赖旧 version 的启停状态 |
| NFS 文件 | 从目标 `source_version` 恢复文件到临时路径后原子 rename | 产生新的文件版本 |

统一约束：

- rollback 必须经过与普通写入相同的审批、加锁、备份和审计链路
- rollback 只允许按 `source` 或 `service + env + source type` 粒度执行，不支持跨多个 source 的裸批量回退
- rollback 完成后会生成新的 `source_version`，目标旧版本保持只读，不复用其 ID 作为 current
- rollback 前必须先做 preflight diff，明确展示“当前版本 -> 目标版本”的影响范围

---

## 3. 系统架构

```mermaid
graph TB
    subgraph clients [客户端]
        WebUI[Web_UI]
        CICD[CI/CD_Pipeline]
    end

    subgraph cc [Config_Center]
        API[Go_API_Server]
        Backup[Backup_Worker]
        DB[(PostgreSQL<br/>仅元数据)]
        GCS[GCS_Bucket<br/>配置值备份]
    end

    subgraph sources [配置源]
        HelmRepo[GitHub_helmcharts]
        K8sSec[K8s_Secret]
        NFS[Filestore_NFS]
        TGRepo[GitHub_terragrunt]
        SM[Secret_Manager]
    end

    WebUI --> API
    CICD --> API
    API --> DB
    API --> GCS
    API --> HelmRepo
    API --> K8sSec
    API --> NFS
    API --> TGRepo
    API --> SM
    Backup --> GCS
    Backup --> DB
```

### Connector 关联

```mermaid
graph LR
    subgraph git [GitHub]
        Helm[HelmValuesConnector]
        TG[TerragruntConnector]
    end

    subgraph cluster [GKE]
        KSec[KubeSecretConnector]
        FS[FilestoreConnector]
    end

    subgraph gcp [GCP]
        SMC[SecretManagerConnector]
    end

    Helm -->|"secret.name 声明"| KSec
    Helm -->|"nfsVolumes 挂载"| FS
    TG -->|"secret_key_ref 引用"| SMC
```

---

## 4. Connector 设计

### 4.1 接口

```go
type Connector interface {
    Type() SourceType
    Import(ctx context.Context, locator string) (*SourceInfo, error)
    ListByServiceEnv(ctx context.Context, service, env string) ([]ConfigItem, error)
    Get(ctx context.Context, key ConfigKey) (*ConfigItem, error)
    Create(ctx context.Context, key ConfigKey, value ConfigValue) (*UpdateResult, error)
    Update(ctx context.Context, key ConfigKey, value ConfigValue) (*UpdateResult, error)
    Delete(ctx context.Context, key ConfigKey) (*UpdateResult, error)
    Snapshot(ctx context.Context, service, env string) (*Snapshot, error)
    IsSensitive() bool
}
```

### 4.2 HelmValuesConnector

| 项目 | 说明 |
|------|------|
| 配置源 | `ClareAI/helmcharts` values YAML |
| 读取 | GitHub API |
| 写入 | 通过 Change Orchestrator 提交 Git 变更（带 expected SHA） |
| 敏感性 | 非敏感（Secret 仅声明名称） |

不同 chart 结构不同，通过 `configmap_field` 适配：

| Chart 类型 | ConfigMap 路径 | Secret 路径 |
|-----------|---------------|-------------|
| wati-mt-latest | `configmap[].data` (多 ConfigMap) | `sharedSecrets[].secretKeyRef` |
| astra-voice-service | `configMap.data.env` (单 ConfigMap) | `secret.name` |

> 单体 chart（如 wati-mt-latest）视为一个 Service，内部按 ConfigMap name 分组。

**漂移检测**：以 values 文件为 desired state，对比 K8s 实际 ConfigMap 值，状态为 `in_sync` / `drifted` / `reconciling` / `blocked`。

检测结果记录 `desired_sha`、`observed_resource_version`、`last_seen_at`。对 Helm 渲染后的 ConfigMap 漂移，优先通过重新触发部署或 re-apply desired state 修复，不允许 UI 直接覆盖 live 值。

### 4.3 KubeSecretConnector

| 项目 | 说明 |
|------|------|
| 配置源 | GKE K8s Secret |
| 读取 | client-go，默认脱敏 |
| 写入 | client-go patch |
| 敏感性 | **敏感**（查看/修改需特权或审批） |

**新增密钥流程**（通过 `change_request` 编排）：

```mermaid
sequenceDiagram
    participant U as 用户
    participant CC as ConfigCenter
    participant Orchestrator as Change_Orchestrator
    participant K8s as K8s_API
    participant GH as GitHub

    U->>CC: 新增密钥
    CC->>Orchestrator: 创建 change_request + 加锁(service, env)
    Orchestrator->>GH: 校验 expected SHA 并提交 values 声明
    Orchestrator->>K8s: 以 idempotency key patch Secret
    Orchestrator-->>CC: 返回 request_id / commit SHA / step status
```

如 Git 提交冲突或 K8s patch 失败，请求进入 `conflicted` 或 `reconcile_required`，后台 reconciler 根据 step log 自动回滚或继续重试，避免人工排查半成功状态。

### 4.4 FilestoreConnector

| 项目 | 说明 |
|------|------|
| 配置源 | Filestore NFS（路径按服务注册配置） |
| 读取 | Pod 挂载 PVC 直接读取 |
| 写入 | 备份原文件 → 写临时文件 → 原子 rename |
| 敏感性 | 非敏感（自动检测疑似敏感字段并标记） |

> NFS 路径因服务而异（如 `/watiapp_files/wati-be/config/` 或 `/watiapp_files/astra/.../models`），导入时从 Helm values 自动提取。

### 4.5 SecretManagerConnector

| 项目 | 说明 |
|------|------|
| 配置源 | GCP Secret Manager（多项目：wati-gke / wati-prod） |
| 读取 | SM API，默认脱敏 |
| 写入 | AddSecretVersion 创建新版本 |
| 敏感性 | **敏感**（查看/修改需特权或审批） |

**命名规则**：新建统一用 `{env}-{service}_{KEY}`（如 `mt-prod-cloud-api-waba-webhook_DB_URI`）。

支持**反向引用查询**：查找哪些 Terragrunt config 引用了此 secret。

### 4.6 TerragruntConfigConnector

| 项目 | 说明 |
|------|------|
| 配置源 | `ClareAI/wati-terragrunt-services` config JSON |
| 路径 | `config/{service}/{env}.json` |
| 读取 | GitHub API |
| 写入 | 通过 Change Orchestrator 提交 Git 变更（带 expected SHA） |

JSON 包含两个字段：`envs[]`（明文）和 `envs_secret{}`（Secret 引用）。

**新增密钥流程**（通过 `change_request` 编排）：

```mermaid
sequenceDiagram
    participant U as 用户
    participant CC as ConfigCenter
    participant Orchestrator as Change_Orchestrator
    participant SM as SecretManager
    participant GH as GitHub

    U->>CC: 新增密钥 key+value
    CC->>Orchestrator: 创建 change_request + 加锁(service, env)
    Orchestrator->>Orchestrator: 生成名称 {env}-{service}_{key}
    Orchestrator->>GH: 校验 expected SHA 并提交 JSON 引用
    Orchestrator->>SM: 以 idempotency key 写入 Secret Version
    Orchestrator-->>CC: 返回 request_id / commit SHA / step status
```

### 4.7 变更编排与冲突控制

所有写入请求统一走 `Change Orchestrator`，而不是由各 Connector 直接同步落库或落外部系统。

| 设计点 | 方案 |
|--------|------|
| 冲突边界 | `service + environment`，同一边界同一时刻只允许一个 `executing` 请求 |
| 幂等键 | 客户端提交 `Idempotency-Key`，重复提交返回同一个 `change_request` |
| 版本预条件 | Git 记录 `expected_head_sha`；K8s 记录 `resourceVersion`；NFS 记录 `checksum`；Secret Manager 记录 `secret version` |
| 版本落账 | 每次成功执行后写入 `source_version`，并推进对应 `source.current_version_id` |
| 回滚方式 | rollback 本质上是 `operation=restore` 的 `change_request`，禁止旁路直接恢复 |
| 执行策略 | 先做 preflight 与备份，再按 step DAG 执行；每步落 step log |
| 失败收敛 | 状态转 `conflicted`、`failed` 或 `reconcile_required`，由后台 worker 自动补偿或重试 |

`change_request` 生命周期：

```text
draft -> pending_approval -> approved -> executing -> succeeded
                                           |-> conflicted
                                           |-> failed
                                           |-> reconcile_required -> reconciling -> succeeded / failed
```

冲突处理规则：

- 同一 `service + env` 已有执行中的请求时，新请求直接返回 `409 Conflict` 和活动 `request_id`
- Git 类写入必须带 `expected_head_sha`；目标分支 HEAD 变化则不覆盖写入，转 `conflicted`
- Secret / NFS 写入必须校验导入时记录的 revision；revision 已变化则终止执行并要求重新导入
- 任何跨系统写入都必须记录 `forward steps` 和 `compensation steps`，禁止出现“调用失败后人工判断是否已执行”的黑箱状态
- rollback 必须先校验当前版本仍然属于同一版本链；若 source 已重新导入或被替换，需先重新建立版本映射后再恢复

### 4.8 漂移检测与自动修复

Config Center 将每个配置源拆成两类状态：

- `desired state`：Git 文件、注册的 NFS 文件快照、受控 Secret 引用
- `observed state`：K8s ConfigMap / Secret、Cloud Run 生效配置、NFS 实际文件

`Drift Detector` 周期扫描并在部署后事件触发增量扫描，生成 `drift_record`：

| 漂移类型 | 示例 | 默认处理 |
|----------|------|----------|
| `apply_lag` | Git 已更新但集群尚未 rollout | 等待部署完成，超过阈值告警 |
| `live_modified` | 集群 ConfigMap 被手工改过 | 生成 repair plan，默认回写 desired state |
| `desired_missing` | Git/注册源存在，live 资源缺失 | 自动重建或触发 rollout |
| `orphan_secret` | Secret 已写入但 Git/JSON 引用缺失 | 进入 `reconcile_required`，优先补声明；失败再清理孤儿资源 |
| `reference_broken` | `secret_key_ref` 指向不存在的 Secret | 阻塞发布并生成修复任务 |

漂移修复规则：

- 非敏感、可重建资源优先自动 reconcile，例如重新部署 ConfigMap、重建缺失引用
- 敏感资源默认生成 `repair plan`，要求 SRE 或审批后执行
- reconcile 只允许从 `desired state` 向 `observed state` 收敛；接受 live 为准必须走显式 import/approve 流程
- 每次修复都创建新的 `change_request`，复用同样的锁、审计和备份逻辑

### 4.9 CRUD 操作总览

**GKE 服务**（操作对象是已导入配置源中的配置项，不创建/删除配置源文件）

| 操作 | 明文配置项 | 密钥配置项 |
|------|----------|----------|
| Create | 在已有 values YAML 中添加 configMap key | 在已有 K8s Secret 中添加 key + 更新 values 声明 |
| Read | 直接展示 | 脱敏，原文需审批 |
| Update | 修改 configMap key 的值 | 修改 K8s Secret key 的值 |
| Delete | 从 configMap 中移除 key | 从 values 移除声明（Secret 中 key 保留） |

**Cloud Run 服务**（操作对象是已导入配置源中的配置项，不创建/删除配置源文件）

| 操作 | 明文配置项 | 密钥配置项 |
|------|----------|----------|
| Create | 在已有 JSON 的 envs 中添加条目 | SM 创建/更新 secret + 在已有 JSON 中添加 secret_key_ref |
| Read | 直接展示 | 引用直接展示，值脱敏需审批 |
| Update 值 | 修改 envs 条目的值 | SM AddSecretVersion |
| Update 引用 | — | 修改 secret_key_ref 指向 |
| Delete | 从 envs 中移除条目 | 从 envs_secret 中移除条目（SM 中 secret 保留） |

---

## 5. 安全与权限

### 5.1 认证

| 方式 | 场景 | 实现 |
|------|------|------|
| Google OAuth 2.0 | Web UI | Google Workspace 账号 |
| API Key | CI/CD | SHA-256 哈希存储，支持过期和撤销 |

### 5.2 RBAC

5 级角色，以 Service + Environment 为权限边界：

| 角色 | 查看配置 | 修改非敏感 | 查看 Secret | 修改 Secret | 管理用户 |
|------|---------|-----------|------------|------------|---------|
| Viewer | 脱敏 | 否 | 需审批 | 否 | 否 |
| Editor | 脱敏 | 是 | 需审批 | 需审批 | 否 |
| Team Leader | 脱敏 | 是 | **直接** | 需审批 | 否 |
| SRE | 脱敏 | 是 | **直接** | 是 | 否 |
| Admin | 脱敏 | 是 | **直接** | 是 | 是 |

### 5.3 Secret 审批流

```mermaid
sequenceDiagram
    participant U as 用户
    participant CC as ConfigCenter
    participant AP as 审批系统
    participant C as Connector

    U->>CC: 请求查看 Secret
    CC->>CC: 检查角色

    alt SRE / TL / Admin
        CC->>C: 读取原文
        CC-->>U: 返回明文 30s 有效
    else Viewer / Editor
        CC->>AP: 发起审批
        CC-->>U: 审批已发起
        AP-->>CC: 审批通过
        U->>CC: 再次请求
        CC->>C: 读取原文
        CC-->>U: 返回明文 5min 有效
    end
```

审批接口为占位设计（`ApprovalProvider` interface），对接第三方系统。

### 5.4 敏感值处理

| 级别 | 来源 | 处理 |
|------|------|------|
| 明确敏感 | K8s Secret / Secret Manager | 强制脱敏 |
| 疑似敏感 | key 名匹配 password/token/secret/api_key/credential/dsn | 标记+脱敏，提示迁移到 Secret |
| 非敏感 | 其他 | 正常展示 |

脱敏规则：长度 <= 6 → `******`；> 6 → 前 2 + `****` + 后 3。

### 5.5 Git 写入

1. 审批通过（特权角色可跳过）
2. API 读取目标分支 HEAD，生成 `expected_head_sha`
3. Change Orchestrator 获取 `service + env` 级别执行锁
4. 通过 GitHub API 提交变更，HEAD 不匹配则请求转 `conflicted`
5. 自动生成 commit message（操作人 + request_id + 受影响服务）
6. 返回 `request_id` + commit SHA 供追踪
7. GitHub Token 存 Secret Manager，仅授予目标仓库 `contents: write`

---

## 6. 备份与审计

### 6.1 存储原则

**PostgreSQL 不存配置值**，只存元数据。

| 存储 | 内容 | 加密 |
|------|------|------|
| GCS | 配置值（变更快照 + 全量快照） | 敏感值 KMS 信封加密 |
| PostgreSQL | 元数据（时间、操作人、key 名、GCS 路径） | 无需加密 |

### 6.2 变更备份

每次增删改自动触发：

```mermaid
graph LR
    Change[配置变更] --> Snap[生成快照]
    Snap --> Sensitive{"敏感?"}
    Sensitive -->|是| KMS[KMS加密]
    Sensitive -->|否| Raw[原文]
    KMS --> GCS[写入GCS]
    Raw --> GCS
    GCS --> DB[DB写元数据]
```

### 6.3 定时快照

CronJob 每日全量快照，按 Service + Environment 维度，存入 GCS。支持任意两个快照 diff 对比。

### 6.4 回滚与恢复

备份用于“保留可恢复材料”，版本控制用于“定义恢复到哪个版本”，rollback 则是“执行一次受控恢复”。

```mermaid
sequenceDiagram
    participant U as 用户
    participant API as ConfigCenter
    participant O as Change_Orchestrator
    participant GCS as GCS
    participant SRC as Source_System

    U->>API: 选择 source_version 发起 rollback
    API->>O: 创建 operation=restore 的 change_request
    O->>O: 计算 current -> target diff
    O->>GCS: 读取目标版本快照
    O->>SRC: 按 connector 语义恢复
    O->>O: 写入新的 source_version
    O-->>API: 返回 restore request_id / new version_id
```

回滚原则：

- rollback 默认是前台触发、后台异步执行，避免长时间占用用户请求
- rollback 必须先产出 dry-run diff，标明受影响 key、引用和版本
- 敏感 source 的 rollback 仍需审批；高风险 rollback 支持 `break-glass` 单独审计
- 失败的 rollback 不回滚 `change_request` 记录，但会继续创建补偿步骤并保持可重试

### 6.5 审计日志

- 仅 INSERT，不可修改/删除
- Detail 字段只记录"哪个 key 变了"，不记录值
- 在线 90 天，归档 GCS

---

## 7. API 设计

Base URL: `/api/v1` | 认证: Bearer Token / X-API-Key | 格式: JSON

### 服务与配置源

```
GET    /services                                    # 服务列表
GET    /services/:svc                               # 服务详情
POST   /services                                    # 注册服务
POST   /services/:svc/envs/:env/sources/import      # 导入配置源
```

### 配置项 CRUD

```
GET    /services/:svc/envs/:env                     # 全部配置
GET    /services/:svc/envs/:env/configs/:type        # 按类型
GET    /services/:svc/envs/:env/configs/:type/:key   # 单项
POST   /services/:svc/envs/:env/configs/:type        # 新增
PUT    /services/:svc/envs/:env/configs/:type/:key   # 修改
DELETE /services/:svc/envs/:env/configs/:type/:key   # 删除
POST   /services/:svc/envs/:env/configs/:type/:key/reveal  # 查看 Secret
```

### 快照与审计

```
POST   /snapshots                  # 创建快照
GET    /snapshots                  # 快照历史
GET    /snapshots/diff?from=X&to=Y # 对比
GET    /audit-logs                 # 审计日志
```

### 变更与漂移

```
POST   /change-requests                            # 创建变更请求
GET    /change-requests/:id                        # 查询状态与 step log
POST   /change-requests/:id/retry                  # 重试失败步骤
GET    /drifts                                     # 漂移列表
POST   /drifts/scan                                # 触发扫描
POST   /drifts/:id/reconcile                       # 执行 repair plan
```

### 数据源版本

```
GET    /sources/:sourceId/versions                 # 版本历史（按数据源）
GET    /sources/:sourceId/versions/:versionId      # 单个版本详情
GET    /sources/:sourceId/diff?from=A&to=B         # 同一数据源版本对比
POST   /sources/:sourceId/versions/:versionId/restore  # 创建 restore change_request
GET    /restore-jobs/:id                              # 查询 rollback 执行状态
```

### 用户

```
GET    /users           # 用户列表
GET    /users/me        # 当前用户
PUT    /users/:id/role  # 分配角色
POST   /api-keys        # 生成 API Key
```

### 响应格式

```json
{ "code": 0, "message": "success", "data": {} }
{ "code": 40301, "message": "insufficient permissions", "data": null }
```

---

## 8. 技术实现

### 8.1 技术栈

| 组件 | 选型 |
|------|------|
| 后端 | Go 1.22+ / Gin |
| 前端 | React + Ant Design |
| 数据库 | PostgreSQL (Cloud SQL) |
| 存储 | GCS + Cloud KMS |
| K8s | client-go |
| GitHub | go-github |
| GCP | google-cloud-go |
| 认证 | Google OAuth 2.0 |
| 部署 | GKE + Docker |

### 8.2 项目结构

```
wati-config-center/
├── cmd/server/main.go
├── internal/
│   ├── server/                  # HTTP server + router + middleware
│   ├── handler/                 # service, config, snapshot, audit, user, auth
│   ├── service/                 # registry, config, snapshot, audit, user
│   ├── orchestrator/            # change_request workflow, lock, retry, compensation
│   ├── connector/               # connector.go, helm_values, kube_secret,
│   │                            # filestore, secret_manager, terragrunt_config
│   ├── auth/                    # oauth, apikey, rbac, approval, middleware
│   ├── backup/                  # change_backup, snapshot, encryption, gcs
│   ├── drift/                   # detector, repair planner, reconciler
│   ├── model/                   # domain entities
│   └── store/                   # PostgreSQL access
├── web/                         # React frontend
├── deploy/                      # K8s manifests
├── migrations/                  # DB migrations
├── Dockerfile
└── go.mod
```

### 8.3 数据库

```sql
-- 服务注册
CREATE TABLE services (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL UNIQUE,
    platform        VARCHAR(50) NOT NULL,
    environments    JSONB NOT NULL DEFAULT '[]',
    config_sources  JSONB NOT NULL DEFAULT '[]',
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 用户
CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       VARCHAR(255) NOT NULL UNIQUE,
    name        VARCHAR(255),
    role        VARCHAR(50) NOT NULL DEFAULT 'viewer',
    scope       JSONB DEFAULT '{}',
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- API Key
CREATE TABLE api_keys (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id),
    name        VARCHAR(255) NOT NULL,
    key_hash    VARCHAR(64) NOT NULL UNIQUE,
    key_prefix  VARCHAR(8) NOT NULL,
    expires_at  TIMESTAMPTZ,
    revoked_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- 审计日志（无配置值）
CREATE TABLE audit_logs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    timestamp   TIMESTAMPTZ DEFAULT NOW(),
    user_email  VARCHAR(255) NOT NULL,
    action      VARCHAR(100) NOT NULL,
    service     VARCHAR(255) NOT NULL,
    environment VARCHAR(100) NOT NULL,
    source_type VARCHAR(50) NOT NULL,
    resource    VARCHAR(500) NOT NULL,
    detail      TEXT
);
CREATE INDEX idx_audit_svc_env ON audit_logs(service, environment, timestamp DESC);

-- 变更请求
CREATE TABLE change_requests (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idempotency_key     VARCHAR(128) NOT NULL UNIQUE,
    service             VARCHAR(255) NOT NULL,
    environment         VARCHAR(100) NOT NULL,
    source_type         VARCHAR(50) NOT NULL,
    operation           VARCHAR(50) NOT NULL,
    status              VARCHAR(50) NOT NULL,
    expected_revision   JSONB NOT NULL DEFAULT '{}',
    step_log            JSONB NOT NULL DEFAULT '[]',
    requested_by        UUID NOT NULL,
    approved_by         UUID,
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_change_requests_scope
    ON change_requests(service, environment, created_at DESC);

-- 配置源版本链
CREATE TABLE source_versions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id           UUID NOT NULL,
    service             VARCHAR(255) NOT NULL,
    environment         VARCHAR(100) NOT NULL,
    source_type         VARCHAR(50) NOT NULL,
    version_no          BIGINT NOT NULL,
    native_version      JSONB NOT NULL DEFAULT '{}',
    parent_version_id   UUID REFERENCES source_versions(id),
    change_request_id   UUID REFERENCES change_requests(id),
    snapshot_gcs_path   VARCHAR(500) NOT NULL,
    checksum            VARCHAR(64) NOT NULL,
    created_by          UUID NOT NULL,
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(source_id, version_no)
);
CREATE INDEX idx_source_versions_scope
    ON source_versions(service, environment, source_type, created_at DESC);

-- 回滚任务
CREATE TABLE restore_jobs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id           UUID NOT NULL,
    target_version_id   UUID NOT NULL REFERENCES source_versions(id),
    request_id          UUID NOT NULL REFERENCES change_requests(id),
    status              VARCHAR(50) NOT NULL,
    dry_run_diff        JSONB NOT NULL DEFAULT '{}',
    created_by          UUID NOT NULL,
    approved_by         UUID,
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW(),
    completed_at        TIMESTAMPTZ
);
CREATE INDEX idx_restore_jobs_source
    ON restore_jobs(source_id, created_at DESC);

-- 漂移记录
CREATE TABLE drift_records (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service             VARCHAR(255) NOT NULL,
    environment         VARCHAR(100) NOT NULL,
    source_type         VARCHAR(50) NOT NULL,
    drift_type          VARCHAR(50) NOT NULL,
    status              VARCHAR(50) NOT NULL,
    desired_revision    JSONB NOT NULL DEFAULT '{}',
    observed_revision   JSONB NOT NULL DEFAULT '{}',
    repair_request_id   UUID REFERENCES change_requests(id),
    first_seen_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at         TIMESTAMPTZ
);
CREATE INDEX idx_drift_scope
    ON drift_records(service, environment, status, last_seen_at DESC);

-- 变更备份元数据（无配置值）
CREATE TABLE config_changes (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    timestamp   TIMESTAMPTZ DEFAULT NOW(),
    user_email  VARCHAR(255) NOT NULL,
    action      VARCHAR(50) NOT NULL,
    service     VARCHAR(255) NOT NULL,
    environment VARCHAR(100) NOT NULL,
    source_type VARCHAR(50) NOT NULL,
    resource    VARCHAR(500) NOT NULL,
    summary     TEXT,
    gcs_path    VARCHAR(500) NOT NULL
);
CREATE INDEX idx_changes_svc_env ON config_changes(service, environment, timestamp DESC);

-- 全量快照元数据
CREATE TABLE snapshots (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service     VARCHAR(255) NOT NULL,
    environment VARCHAR(100) NOT NULL,
    source_type VARCHAR(50) NOT NULL,
    item_count  INT DEFAULT 0,
    gcs_path    VARCHAR(500) NOT NULL,
    checksum    VARCHAR(64) NOT NULL,
    encrypted   BOOLEAN DEFAULT FALSE,
    created_by  UUID NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_snap_svc_env ON snapshots(service, environment, created_at DESC);
```

### 8.4 部署

```mermaid
graph TB
    subgraph gke [GKE]
        Ingress[Ingress_HTTPS] --> Svc[K8s_Service]
        Svc --> Pod1[Pod_1]
        Svc --> Pod2[Pod_2]
        Cron[Backup_CronJob]
    end

    subgraph deps [GCP_依赖]
        SQL[(Cloud_SQL)]
        Bucket[GCS]
        Key[KMS]
        SecMgr[Secret_Manager]
    end

    Pod1 --> SQL
    Cron --> Bucket
    Pod1 -->|Workload_Identity| SecMgr
    Pod1 -->|Workload_Identity| Key
```

IAM: `secretmanager.admin`, `cloudkms.cryptoKeyEncrypterDecrypter`, `storage.objectAdmin`, `cloudsql.client`

---

## 9. 开发计划

| Phase | 内容 | 周期 |
|-------|------|------|
| 1 | Go 骨架 + PostgreSQL + OAuth + RBAC + 审计 | 1-2w |
| 2 | 5 个 Connector + 漂移检测 + 审批流 | 2-3w |
| 3 | GCS+KMS 备份 + 快照 diff + CronJob | 1w |
| 4 | Web UI（服务列表/配置编辑/审批交互/快照对比） | 2w |
| 5 | Docker + K8s manifests + Workload Identity + E2E | 1w |
