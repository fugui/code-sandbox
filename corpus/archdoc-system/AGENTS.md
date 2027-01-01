# AGENTS.md — 全局架构铁律（L1 顶层）

本仓为 `CODE_SANDBOX` 联邦文档体系顶层事实源（SSOT）。所有架构文档评审、Agent 编码与 MR 门禁须遵守以下规则：

## 1. 跨仓引用规则
- 仓内引用使用相对路径；跨仓引用**严禁**写相对路径或硬编码 URL，统一使用 `doc://` 或 `contract://` 逻辑 ID，并同步填入 YAML Frontmatter `depends_on`。
- 强 Schema 契约字段以 `.proto` 为准，禁止在 Markdown 中手工复制字段明细。

## 2. Frontmatter 1.0 必填项
- 非 `README.md` / `AGENTS.md` 正文必须声明 `id`、`layer`、`subsystem`、`doc_kind`、`status`、`owner`。
- 禁止在文档或配置中提交明文密钥、Token 或口令。

## 3. 安全与实时性红线
- 涉及 `sil_level: SIL-2` 的运动控制路径改动必须经过双人评审与边界/异常测试。
- 涉及 `pg/*.proto` 的破坏性字段删除或编号重排必须同步通知所有上下游调用方。

## 4. MCP 跨仓检索指引
- 仓内定位优先使用本地检索；跨仓影响面评估与上游约束读取统一调用 `search_architecture`、`trace_impact` 与 `read_doc`。
