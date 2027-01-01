---
id: "doc://sys/safety/interlock"
title: "整机安全联锁与故障降级红线"
layer: "system"
subsystem: "system"
doc_kind: "standard"
status: "active"
owner: "zhangmingyuan"
sil_level: "SIL-2"
depends_on:
  - "doc://sys/architecture/overview"
---

# 整机安全联锁与故障降级红线

## 1. 安全完整性分级

- **SIL-2 关键路径**：多轴伺服运动控制、急停联锁与帧缓冲解析，严禁无界拷贝、未捕获除零及悬空线程引用。
- **交易一致性路径**：库存预占失败须快速拒绝；扣款或支付失败必须执行幂等补偿释放（Release / Refund）。

## 2. 跨仓变更红线

1. 所有对外 `pg/*.proto` 契约严禁破坏性修改现有字段编号。
2. 所有参与跨系统摘要计算的集合遍历必须在序列化前显式排序。
3. 生产凭据仅允许通过环境变量或密钥中心注入，禁止硬编码。
