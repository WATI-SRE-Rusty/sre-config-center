# Slack #internal-devops-request 配置请求分析报告

> **数据范围**: 2026-03-15 ~ 2026-04-15（一个月）  
> **数据源**: Slack 频道 `#internal-devops-request` (C05V19URAH1)  
> **目的**: 评估 Config Center 对 SRE 工作的潜在帮助

---

## 1. 总体指标


| 指标               | 数值              |
| ---------------- | --------------- |
| **配置相关请求总数**     | **37 个独立请求**    |
| **涉及配置项总数**      | **~80+ 个 key**  |
| **涉及服务数**        | **~20 个不同服务**   |
| **涉及请求人数**       | **~15 人**       |
| **处理请求的 SRE 人数** | **~4 人**        |
| **请求频率**         | **约 1.2 次/工作日** |


---

## 2. 请求分类统计

### 2.1 按操作类型 (CRUD)


| 类型                     | 数量  | 占比  | 描述                  |
| ---------------------- | --- | --- | ------------------- |
| **Create（新建配置）**       | 18  | 49% | 新服务配置 + 新增环境变量      |
| **Read（查看配置值）**        | 7   | 19% | 请求查看/DM secret 或配置值 |
| **Update（修改配置）**       | 6   | 16% | 修改已有配置值或引用          |
| **Troubleshoot（配置排障）** | 6   | 16% | ConfigMap 错误、配置未生效等 |


### 2.2 按环境


| 环境                           | 数量  | 占比  |
| ---------------------------- | --- | --- |
| Non-Production（dev/qa/stage） | 26  | 70% |
| Production（prod/eu-prod）     | 11  | 30% |


### 2.3 按配置源


| 配置源                           | 涉及请求数 | 占比  | Config Center 对应 Connector |
| ----------------------------- | ----- | --- | -------------------------- |
| Helm Values / ConfigMap       | 13    | 35% | HelmValuesConnector        |
| K8s Secret                    | 6     | 16% | KubeSecretConnector        |
| Cloud Run / Terragrunt Env    | 6     | 16% | TerragruntConfigConnector  |
| GCP Secret Manager / API Keys | 7     | 19% | SecretManagerConnector     |
| DNS / CloudFlare / Other      | 5     | 14% | (超出 Config Center 范围)      |


---

## 3. 详细请求清单

### 3.1 Create — 新服务配置初始化（6 个请求，~45 个配置项）


| #   | 日期    | 请求人          | 服务                 | 环境               | 配置项数    | 含 Secret          |
| --- | ----- | ------------ | ------------------ | ---------------- | ------- | ----------------- |
| 1   | 03-16 | Potter Wu    | cdp-segment        | mt-dev           | ~4 (DM) | 是                 |
| 2   | 03-16 | Potter Wu    | cdp-cdc            | mt-dev           | 4       | 是(URI)            |
| 3   | 03-17 | Zhongnuo Yan | tiktok-service     | mt-dev-analytics | 10      | 是(APP_SECRET, DB) |
| 4   | 04-07 | Deren Wang   | ads-intel-platform | dev              | 13      | 是(多个 API Key)     |
| 5   | 04-08 | Lam Nguyen   | (new service)      | dev              | ~3      | 是                 |
| 6   | 04-10 | Lam Nguyen   | clear-data-retool  | dev              | 1       | 是(API_KEY)        |


### 3.2 Add — 向已有服务新增环境变量（12 个请求，~35 个配置项）


| #   | 日期    | 请求人            | 服务                                            | 环境               | 配置项数 | 含 Secret |
| --- | ----- | -------------- | --------------------------------------------- | ---------------- | ---- | -------- |
| 1   | 03-17 | Aaditya Sharma | dev-zoom-calendly-automation                  | dev              | 4    | 否        |
| 2   | 03-20 | Aaditya Sharma | dev-zoom-calendly-automation                  | dev              | 4    | 是        |
| 3   | 03-21 | Nhi Luong      | (sprint-09 batch)                             | mt-dev           | 6    | —        |
| 4   | 03-23 | Aaditya Sharma | mt-dev-integration-sync-tenantdb-to-chargebee | mt-dev           | 5    | 否        |
| 5   | 04-02 | Aaditya Sharma | dev-zoom-calendly-automation                  | dev              | 1    | 是        |
| 6   | 04-03 | Potter Wu      | wati-cdp-data-process                         | mt-dev-inbox     | 1    | 否        |
| 7   | 04-05 | Nhi Luong      | (sprint-11 batch)                             | mt-dev           | ~6   | —        |
| 8   | 04-08 | Hao Nguyen     | (BE)                                          | mt-dev-analytics | 1    | 是        |
| 9   | 04-08 | Kien Nguyen    | (K8s deployment)                              | —                | ~3   | 是        |
| 10  | 04-09 | Lam Nguyen     | (new service)                                 | dev              | 1    | 否        |
| 11  | 04-09 | Lam Nguyen     | (new service)                                 | dev              | 1    | 是        |
| 12  | 04-10 | Lam Nguyen     | clear-data-retool                             | dev              | 1    | 是        |


### 3.3 Read — 查看/索取配置值（7 个请求）


| #   | 日期    | 请求人            | 查找的配置                                           | 服务/环境                         | 敏感    |
| --- | ----- | -------------- | ----------------------------------------------- | ----------------------------- | ----- |
| 1   | 03-18 | Aaditya Sharma | GOOGLE_APPLICATION_CREDENTIALS (SA clientEmail) | prod-zoom-calendly-automation | 是     |
| 2   | 03-19 | Phong Le Tran  | facebook.access_token                           | whatsapp_service / mt-prod    | **是** |
| 3   | 03-27 | Hieu Nguyen    | AppSettings:GoogleClientSecret                  | mt-dev-shopify, mt-dev        | **是** |
| 4   | 03-31 | Zhongnuo Yan   | AppSettings:FacebookLogin:AppId, AppSecret      | api / mt-prod                 | **是** |
| 5   | 04-01 | (user)         | AUTH_API_KEYS                                   | wps-payment-service / mt-prod | **是** |
| 6   | 04-02 | Nguyen         | Gemini API Key                                  | —                             | **是** |
| 7   | 04-09 | Lam Nguyen     | DB_NAME                                         | prod                          | 否     |


### 3.4 Update — 修改已有配置（6 个请求）


| #   | 日期    | 请求人           | 操作内容                                          | 环境            |
| --- | ----- | ------------- | --------------------------------------------- | ------------- |
| 1   | 03-16 | Ken Yeung     | CloudFlare GEO 配置                             | prod          |
| 2   | 03-24 | Alex          | 补充 wati-demo4 缺失配置                            | dedicated     |
| 3   | 03-27 | Jifan Yang    | Update helmchart secret keys of Dify services | astra-eu-prod |
| 4   | 04-03 | Phong Le Tran | Update mailgun api_key                        | mt-dev-inbox  |
| 5   | 04-06 | Kien Nguyen   | CloudFlare redirect rule                      | prod          |
| 6   | 04-10 | Hugo Prathama | DNS SPF record update                         | prod          |


### 3.5 Troubleshoot — 配置问题排查（6 个请求）


| #   | 日期    | 请求人           | 问题描述                             | 根因           |
| --- | ----- | ------------- | -------------------------------- | ------------ |
| 1   | 03-17 | Hien Trinh    | mt-dev 服务不可用                     | 配置检查         |
| 2   | 03-23 | Kien Nguyen   | ConfigMap 不正确导致报错，需重启            | ConfigMap 漂移 |
| 3   | 03-26 | Jifan Yang    | CI/CD `secret` vs `secrets` 语法错误 | secrets 引用错误 |
| 4   | 03-27 | Dzung         | Pricing V2 → Billing 网络错误        | 需检查配置        |
| 5   | 03-30 | Deren Wang    | demo-4 升级后 config & DB 更新遗漏      | 配置同步遗漏       |
| 6   | 04-03 | Phong Le Tran | 配置更新后重启仍未生效                      | 生效机制不清       |


---

## 4. 关键发现与痛点

### 4.1 Secret 通过 DM 传递 — 安全隐患

**出现频次**: 至少 **12 次**（约 32% 的请求涉及 DM 传 secret）

典型模式:

> "i will DM u the values"  
> "pls DM me the value of..."  
> "Secret // will send in DM"

**问题**:

- 无审计记录
- Secret 明文留存在 Slack DM 历史中
- 无法追溯谁在何时查看了什么 secret
- 违反最小权限原则（SRE 必须看到所有 secret）

### 4.2 Sprint 批量配置变更 — 高负担重复工作

**出现频次**: 每 2 周 1 次（跟随 sprint 发布节奏）

已发现的 sprint 批量请求:

- **Sprint-09** (03-21): 6 config changes + 8 DB changes
- **Sprint-11** (04-05): config changes + DB changes

**问题**:

- SRE 需手动逐条从 Notion release note 中提取配置项
- 手动修改 Helm values YAML 或 Terragrunt JSON
- 手动创建 PR，等待 review、merge、deploy
- 整个流程耗时 **4-8 小时/sprint**

### 4.3 配置查看权限缺失 — 开发者完全依赖 SRE

**出现频次**: **7 次/月**（平均每周近 2 次）

开发者无法自行查看:

- K8s ConfigMap 中的值
- K8s Secret 中的值
- GCP Secret Manager 中的值
- Helm values 文件的完整内容

**问题**:

- SRE 成为信息瓶颈
- 开发者调试被阻塞，等待 SRE 回复
- 典型响应时间: 30min ~ 4h（取决于 SRE 在线情况）

### 4.4 ConfigMap 漂移 — 无检测机制

**出现频次**: 至少 **2 次**

- 03-23: "configmap is incorrect so it cause error"
- 04-03: "the key has not been updated"

**问题**:

- 有人直接 `kubectl edit` 修改了 ConfigMap
- Helm values 与 K8s 实际状态不一致
- 无自动检测，靠人发现报错才知道

### 4.5 新服务配置初始化 — 高频且复杂

**出现频次**: **6 次/月**

每个新服务平均 **8-10 个配置项**，其中 60% 以上含 secret。

典型新服务配置流程:

1. 开发者在 Slack 中列出所有配置项
2. Secret 值通过 DM 传递
3. SRE 手动创建 Helm values / Terragrunt config
4. SRE 手动创建 K8s Secret / Secret Manager
5. 创建 PR，等待 merge
6. Deploy，验证

**问题**: 整个流程涉及 5+ 个系统操作，耗时 **1-3 小时/服务**

---

## 5. Config Center 能力覆盖评估

### 5.1 可完全自动化的请求 (可自助完成，无需 SRE 介入)


| 请求类型               | 数量/月 | 预估单次耗时(当前) | Config Center 方案 |
| ------------------ | ---- | ---------- | ---------------- |
| 查看非敏感配置值           | 3    | 30min-2h   | Web UI 直接浏览      |
| 新增 ConfigMap 配置    | 8    | 30min-1h   | UI 编辑 → 自动 PR    |
| 新增 Terragrunt 明文配置 | 3    | 30min-1h   | UI 编辑 → 自动 PR    |
| Sprint 批量配置变更      | 2    | 4-8h       | 批量导入 → 自动 PR     |
| ConfigMap 漂移检测     | 持续   | —          | 自动检测 + 告警        |


**可节省 SRE 时间**: 约 **20-30 小时/月**

### 5.2 可部分自动化的请求 (需审批但不需 SRE 代操作)


| 请求类型         | 数量/月 | 预估单次耗时(当前) | Config Center 方案     |
| ------------ | ---- | ---------- | -------------------- |
| 查看 Secret 原文 | 4    | 15min-1h   | 审批流 → 限时 reveal      |
| 新增/修改 Secret | 8    | 30min-2h   | UI 提交 → 审批 → 自动写入    |
| 新增 Secret 引用 | 4    | 1-2h       | UI 配置 → 自动创建 SM + PR |


**可节省 SRE 时间**: 约 **15-25 小时/月**

### 5.3 超出 Config Center 范围的请求


| 请求类型              | 数量/月 | 说明                       |
| ----------------- | ---- | ------------------------ |
| DNS/CloudFlare 配置 | 3    | 需单独系统                    |
| 新服务 CI/CD 初始化     | 6    | Config 部分可覆盖，CI/CD 需独立工具 |
| DB 脚本执行           | 4    | 超出范围                     |
| IAM/权限变更          | 3    | 超出范围                     |


---

## 6. ROI 估算

### 6.1 时间节省


| 指标            | 当前       | 使用 Config Center 后 | 节省            |
| ------------- | -------- | ------------------ | ------------- |
| SRE 配置相关工时/月  | ~55-70h  | ~10-15h            | **~45-55h/月** |
| 开发者等待时间/次     | 30min-4h | <5min (自助)         | **>80%**      |
| Sprint 配置变更耗时 | 4-8h     | 30min-1h           | **>85%**      |
| 新服务配置初始化      | 1-3h     | 15-30min           | **>75%**      |
| Secret 查看响应时间 | 15min-1h | <2min (审批后)        | **>90%**      |


### 6.2 安全改善


| 风险              | 当前状态         | 使用 Config Center 后 |
| --------------- | ------------ | ------------------ |
| Secret 明文 DM 传递 | 每月 12+ 次     | **0 次**（UI 直接操作）   |
| Secret 查看无审计    | 无记录          | **100% 审计**        |
| ConfigMap 漂移    | 无检测          | **自动检测 + 告警**      |
| 配置变更追溯          | 靠 Slack 聊天记录 | **完整审计日志**         |
| 人工操作失误          | 偶发           | **模板化 + 校验**       |


### 6.3 效率提升


| 维度        | 改善                     |
| --------- | ---------------------- |
| SRE 被中断频次 | 从 ~1.2 次/天 降至 ~0.2 次/天 |
| 开发者自助率    | 从 0% 提升至 ~70%          |
| 配置可见性     | 从"问 SRE 才知道" 到"登录即可看"  |
| 跨环境配置对比   | 从手动 diff 到一键对比         |


---

## 7. 高频请求人 Top 5


| 排名  | 请求人                | 请求次数 | 主要请求类型                 |
| --- | ------------------ | ---- | ---------------------- |
| 1   | Aaditya Sharma     | 6    | 新增 env vars, 查看 secret |
| 2   | Lam (Dylan) Nguyen | 5    | 新增配置, 查看配置值            |
| 3   | Potter Wu          | 4    | 新服务配置, 新增配置            |
| 4   | Nhi Luong          | 3    | Sprint 批量配置变更          |
| 5   | Kien Nguyen        | 3    | 配置排障, 更新               |


---

## 8. 结论

### Config Center 对 SRE 工作的核心价值

1. **消除 SRE 作为配置中间人** — 当前 70%+ 的配置请求可通过 Config Center 自助完成，SRE 仅需在审批环节介入
2. **消除 Secret DM 传递** — 每月 12+ 次的不安全 secret 传递将完全通过平台化操作替代
3. **Sprint 配置变更效率提升 85%+** — 从 4-8 小时手动操作降至 30 分钟批量处理
4. **SRE 月均节省 45-55 小时** — 相当于释放约 30% 的一个 SRE FTE
5. **配置漂移检测从 0 到 100%** — 自动发现手动修改导致的不一致

### 建议优先级


| 优先级    | Connector / 功能                       | 覆盖请求数/月  | 理由                             |
| ------ | ------------------------------------ | -------- | ------------------------------ |
| **P0** | HelmValuesConnector + ConfigMap 漂移检测 | 15       | 占请求量最大，sprint 配置变更主力           |
| **P0** | KubeSecretConnector + 审批流            | 8        | 消除 DM 传 secret 的安全风险           |
| **P1** | TerragruntConfigConnector            | 6        | 覆盖 Cloud Run 服务配置              |
| **P1** | SecretManagerConnector               | 5        | 与 Terragrunt secret_key_ref 联动 |
| **P2** | FilestoreConnector                   | 2        | 使用频次较低                         |
| **P2** | 统一配置浏览 UI                            | 7 (Read) | 消除查看配置值对 SRE 的依赖               |


