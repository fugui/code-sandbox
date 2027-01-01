---
id: "doc://sys/architecture/overview"
title: "系统全局架构总览"
layer: "system"
subsystem: "system"
doc_kind: "architecture"
status: "active"
owner: "zhangmingyuan"
depends_on: []
---

# 系统全局架构总览

本系统覆盖精密运动控制与实时交易清结算两大域，由 **3 个子系统、9 个独立微服务仓与 3 个联邦架构文档仓**构成。

```mermaid
flowchart TB
    Sys["L1 archdoc-system<br/>全局注册表 / 安全红线 / Release Manifest"]
    Prod["L1.5 archdoc-product<br/>产品总览 / 跨子系统流程 / 规范"]
    SubM["L2 archdoc-subsystem-motion<br/>状态机 / 实时性 / 排障手册"]

    Sys --> Prod
    Prod --> SubM
    SubM --> Cpp["demo-cpp-motion-ctrl (C++17)"]
    Prod --> Trade["交易结算域 (6 Go + 1 Java)"]
    Prod --> Risk["demo-py-risk-api (Python)"]
```

## 顶层治理边界

| 层级 | 承载仓库 | 事实源职责 |
| :--- | :--- | :--- |
| **L1 系统级** | `archdoc-system` | 全局逻辑注册表、术语同义词典、安全联锁红线、发版基线 |
| **L1.5 产品级** | `archdoc-product` | 跨子系统交互链路、编码护栏与产品级 ADR |
| **L2 子系统级** | `archdoc-subsystem-motion` | 运动控制状态机、控制周期预算与联合排障手册 |
