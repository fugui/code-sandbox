---
id: "doc://sys/adr/0001-federated-docs"
title: "ADR-0001 采用联邦三层 Docs-as-Code 架构"
layer: "system"
subsystem: "system"
doc_kind: "adr"
status: "implemented"
owner: "zhangmingyuan"
depends_on:
  - "doc://sys/architecture/overview"
---

# ADR-0001：采用联邦三层 Docs-as-Code 架构

## 背景

多语言服务仓与跨子系统规范若全部集中至单一仓库，会引发高频评审冲突；若完全分散在业务仓，又缺失整机视角与安全基线。

## 决策

按评审权与变更频率划分为 `archdoc-system`（全局）、`archdoc-product`（产品）、`archdoc-subsystem-*`（子系统）三层独立文档仓，跨仓统一采用 `doc://` 与 `contract://` 逻辑 ID 关联，并通过 `releases/*/manifest.yaml` 锁定整机版本基线。

## 后果

- 业务子系统未显式绑定文档仓时，可沿架构树向上继承产品级文档仓；
- CI 与 MCP 索引层可直接基于 YAML Frontmatter 构建跨仓依赖图谱。
