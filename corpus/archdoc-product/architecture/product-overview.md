---
id: "doc://product/sandbox/overview"
title: "CODE_SANDBOX 产品总体架构"
layer: "system"
subsystem: "product-sandbox"
doc_kind: "architecture"
status: "active"
owner: "zhangmingyuan"
depends_on:
  - "doc://sys/architecture/overview"
  - "doc://sys/safety/interlock"
---

# CODE_SANDBOX 产品总体架构

产品涵盖三大子系统与 9 个独立服务仓，支持运动控制闭环与高并发交易清结算两条核心链路。

```mermaid
flowchart LR
    CLI["demo-trade-cli"] --> GW["demo-trade-order-gateway"]
    GW --> ACC["demo-trade-account-svc"]
    GW --> INV["demo-trade-inventory-svc"]
    GW --> RISK["demo-py-risk-api"]
    GW --> ALI["demo-trade-payment-alipay"]
    GW --> WX["demo-trade-payment-wechat"]
    ALI --> BILL["demo-java-billing-svc"]
    WX --> BILL
    MC["demo-cpp-motion-ctrl"]
```

## 子系统文档仓继承关系

- `SBX_MOTION`：显式绑定 `archdoc-subsystem-motion`（独立 L2 仓）；
- `SBX_TRADE`：向上继承本仓 `archdoc-product`；
- `SBX_RISK`：向上继承本仓 `archdoc-product`。
