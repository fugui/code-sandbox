---
id: "doc://motion/subsys/adr/0001-control-cycle"
title: "ADR-0001 采用 10ms 主控制周期"
layer: "subsystem"
subsystem: "motion"
doc_kind: "adr"
status: "implemented"
owner: "linzhiyuan"
depends_on:
  - "doc://motion/subsys/realtime-safety"
---

# ADR-0001：采用 10ms 主控制周期

## 背景

旧版历史架构采用 50ms 阻塞轮询，无法满足当前多轴同步与异步遥测上报需求。

## 决策

将主控制周期收敛为 `10ms`，并将传感器采样率固定为 `200Hz`，通过配置校验模块强制保障 `cycle_ms > 0`。

## 后果

- 显著提升定位响应速度；
- 对热路径内的锁竞争、线程生命周期与内存泄漏更加敏感。
