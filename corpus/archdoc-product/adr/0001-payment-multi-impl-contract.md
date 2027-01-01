---
id: "doc://product/sandbox/adr/0001-payment-contract"
title: "ADR-0001 支付渠道采用同契约多实现部署"
layer: "system"
subsystem: "trade"
doc_kind: "adr"
status: "implemented"
owner: "zhoujiahe"
depends_on:
  - "doc://product/sandbox/trade-flow"
---

# ADR-0001：支付渠道采用同契约多实现部署

## 背景

交易网关需要同时接入支付宝与微信支付两个独立发布周期的渠道服务，并保证对外接口语义统一。

## 决策

`demo-trade-payment-alipay` 与 `demo-trade-payment-wechat` 各自独立成仓，共享同一 `tradegw.payment.v1.PaymentService` 契约定义；由 `demo-trade-order-gateway` 按渠道字段动态路由分发。

## 后果

- 单渠道故障隔离，可独立升级回滚；
- 任一实现仓变更 `pg/payment.proto` 时必须通过契约门禁检查与双仓一致性评审。
