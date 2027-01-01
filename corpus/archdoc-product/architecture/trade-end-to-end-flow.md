---
id: "doc://product/sandbox/trade-flow"
title: "交易下单三跳端到端链路"
layer: "system"
subsystem: "trade"
doc_kind: "architecture"
status: "active"
owner: "zhoujiahe"
depends_on:
  - "doc://product/sandbox/overview"
  - "contract://tradegw/order.v1.OrderGatewayService"
  - "contract://tradegw/payment.v1.PaymentService"
---

# 交易下单三跳端到端链路

```mermaid
sequenceDiagram
    participant C as demo-trade-cli
    participant G as order-gateway
    participant I as inventory-svc
    participant R as py-risk-api
    participant A as account-svc
    participant P as payment-alipay/wechat
    participant B as java-billing-svc

    C->>G: POST /api/orders
    G->>I: POST /api/inventory/reserve
    G->>R: POST /api/risk/evaluate
    G->>A: POST /api/accounts/debit
    G->>P: POST /api/payments/charge
    P->>B: POST /api/billing/records
    G-->>C: 200 OrderResponse
```

## 补偿与回滚原则

- 风控拒绝或余额不足时，网关必须立即调用 `inventory-svc` 释放预占库存；
- 支付扣款失败时，网关必须依次补偿退款（`account-svc`）与库存释放（`inventory-svc`）。
