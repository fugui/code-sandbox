# CodeBench 现网数字孪生靶场 (`code-sandbox`)

用于在封闭网络开发环境中模拟真实代码托管、跨系统事件联动与多语言活体靶场，统一支撑 `code-shield`、`code-archdoc`、`code-pipeline` 与 `code-contract` 四端联调与演示（直接对接真实 LLM，不提供 mock LLM）。

## 1. 架构概览

```text
code-sandbox serve (:9085)
├── Git Smart HTTP (git-http-backend CGI)  -> http://127.0.0.1:9085/sandbox/<repo>.git
├── GitLab v4 / v1 兼容 API                -> http://127.0.0.1:9085/api/v4/...
└── Mock 外部接收器 (邮件 / 三方 CI)       -> http://127.0.0.1:9085/_mock/{notify,ci,events}
```

可配合升级后的 `code-pipeline/gitlab-proxy (:9080)` 模拟企业网关、Webhook 多播与 `403 CH.00401008` / `429` 故障注入。

## 2. 内置靶场仓群与外置真值

| 仓库名 | ProjectID | 语言 | 说明 |
| :--- | :--- | :--- | :--- |
| `demo-cpp-motion-ctrl` | `1001` | C++17 | 主力靶场：4 业务模块 + `pg/*.proto` + 旧文档 + 单测（覆盖 10 大专项正反样本） |
| `demo-go-trade-gateway` | `1002` | Go | 交易网关：预置已合并/未合并陈旧分支与缺失保护分支（供合规巡检与一键合格） |
| `demo-py-risk-api` | `1003` | Python | 风控引擎：规则阈值、SQL 查询与单元测试正反样本 |
| `demo-java-billing-svc` | `1004` | Java | 对账服务：无序/有序集合摘要正反样本 |

> 所有正反样本标注均外置存放在 [`benchmarks/truth.json`](./benchmarks/truth.json)，靶场源码本身不包含任何剧透注释。

## 3. 快速开始

```bash
# 1. 构建并校验（含 Go / C++ / Python 语法检查与隔离 PG 播种单测）
make test && make build

# 2. 初始化本地裸仓并播种共享数据库（需先配置 config.yaml）
#    幂等写入：8 个三级部门树 + 13 名研发人员 + 1 Product/3 Subsystem/5 Group/15 Module 四级架构树 + 4 个绑定好的代码仓（含真实 main HEAD SHA）
cp config.yaml.example config.yaml
./code-sandbox up

# 3. 启动本地 Git + GitLab v4 + Mock 服务（默认 :9085）
./code-sandbox serve
```

也可直接从工作区根目录通过 Tmux 一键拉起：

```bash
cd /home/fugui/codes
./start.sh --full --sandbox
```

## 4. 四端子系统对接配置示例

### `code-archdoc/config.yaml`
```yaml
codearts:
  base_url: "http://127.0.0.1:9085/api/v4" # 若需故障注入，可改为 :9080/api/v4
  token: "sandbox-local-token"
```

### `code-pipeline/gitlab-proxy/config.yaml`
```yaml
upstream_base_url: "http://127.0.0.1:9085/api/v4"
gitlab_token: "sandbox-local-token"
webhook_target_urls:
  - "http://127.0.0.1:8082/api/webhook"
  - "http://127.0.0.1:9085/_mock/ci/webhook"
```

### `code-shield/config.yaml`
直接从共享库 `repositories` 中选择 `demo-cpp-motion-ctrl` 等 `source_type='sandbox'` 仓发起扫描（底层经 `code-common/backend/gitsync` 从 `http://127.0.0.1:9085/sandbox/*.git` 克隆）。

## 5. 动态演进剧本与精度评测

```bash
# 查看全部剧本
./code-sandbox list-scenarios

# 触发常用演进剧本
./code-sandbox scenario shield-slot-drift
./code-sandbox scenario shield-auto-close
./code-sandbox scenario shield-mr-debate
./code-sandbox scenario archdoc-code-drift
./code-sandbox scenario archdoc-writeback-check
./code-sandbox scenario pipeline-noncomply
./code-sandbox scenario reset-repos

# 评测 code-shield 导出的 JSON 报告
./code-sandbox eval --report ./shield-report.json --truth ./benchmarks/truth.json

# 安全清理数据库沙箱记录（绝不删除非沙箱业务数据）
./code-sandbox down --remove-files
```
